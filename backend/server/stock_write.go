package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"regexp"
	"strconv"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type revisionConflict struct{ revision, quantity string }

func (e *revisionConflict) Error() string { return "Revisi stok telah berubah." }
func (e *revisionConflict) Unwrap() error { return &problem{409, "STOCK_REVISION_CONFLICT", e.Error()} }

type stockResult struct {
	Item     string  `json:"stock_item_id"`
	Quantity string  `json:"quantity"`
	Event    *string `json:"event_id"`
	Revision string  `json:"stock_revision"`
	Opening  bool    `json:"opening_set"`
	Changed  bool    `json:"changed"`
}

func stockWrite(kind string) catalogAction {
	return func(r *catalogRequest) (any, error) {
		ctx := r.Context()
		key := r.Header.Get("Idempotency-Key")
		if !uuidPattern.MatchString(key) {
			return nil, bad
		}
		required, optional := "quantity", ""
		switch kind {
		case "RECEIPT":
			optional = "reason"
		case "ADJUSTMENT":
			required = "counted_quantity expected_stock_revision reason"
		}
		f, err := input(r.w, r.Request, required, optional)
		if err != nil {
			return nil, err
		}
		if kind == "RECEIPT" && f.value("quantity") == "0" {
			return nil, invalid
		}
		payload, err := json.Marshal(f)
		if err != nil {
			return nil, err
		}
		op := "STOCK_" + kind
		replay, err := claimOperation(r, op, key, payload)
		if err != nil || replay != nil {
			return replay, err
		}
		// Allow replay of older receipts without notes, but require notes on new ones.
		if kind == "RECEIPT" && f.value("reason") == nil {
			return nil, invalid
		}
		result, err := applyStock(r, kind, f)
		if err != nil {
			return nil, err
		}
		body, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		_, err = r.tx.Exec(ctx, `UPDATE pos.idempotency_records SET response_body=$4,response_status=$5,stock_event_id=$6
			WHERE actor_id=$1 AND operation=$2 AND request_key=$3::text::uuid`, r.user.ID, op, key, body, r.status, result.Event)
		return result, err
	}
}

func claimOperation(r *catalogRequest, op, key string, payload []byte) (json.RawMessage, error) {
	ctx := r.Context()
	hash := sha256.Sum256(append([]byte(r.URL.Path+"\n"), payload...))
	tag, err := r.tx.Exec(ctx, `INSERT INTO pos.idempotency_records(actor_id,operation,request_key,request_digest)
		VALUES($1,$2,$3::text::uuid,$4) ON CONFLICT DO NOTHING`, r.user.ID, op, key, hash[:])
	if err != nil || tag.RowsAffected() != 0 {
		return nil, err
	}
	var stored []byte
	var body json.RawMessage
	err = r.tx.QueryRow(ctx, `SELECT request_digest,response_status,response_body FROM pos.idempotency_records
		WHERE actor_id=$1 AND operation=$2 AND request_key=$3::text::uuid`, r.user.ID, op, key).Scan(&stored, &r.status, &body)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(stored, hash[:]) {
		return nil, &problem{409, "IDEMPOTENCY_CONFLICT", "Kunci sudah dipakai untuk permintaan lain."}
	}
	r.replay = true
	return body, nil
}

func applyStock(r *catalogRequest, kind string, f fields) (stockResult, error) {
	ctx := r.Context()
	res := stockResult{Item: r.PathValue("item")}
	var archived bool
	if err := r.tx.QueryRow(ctx, `SELECT p.archived_at IS NOT NULL FROM pos.stock_items i
		JOIN pos.products p ON p.id=i.product_id WHERE i.id=$1 FOR SHARE OF p`, res.Item).Scan(&archived); err != nil {
		return res, err
	}
	if archived {
		return res, productArchived
	}
	var revision int64
	err := r.tx.QueryRow(ctx, `SELECT quantity::text,revision,opening_set_at IS NOT NULL
		FROM pos.stock_balances WHERE stock_item_id=$1 FOR UPDATE`, res.Item).Scan(&res.Quantity, &revision, &res.Opening)
	if err != nil {
		return res, err
	}
	res.Revision = strconv.FormatInt(revision, 10)
	value := f.value("quantity")
	switch kind {
	case "OPENING":
		if res.Opening {
			return res, &problem{409, "OPENING_ALREADY_SET", "Stok awal sudah ditetapkan."}
		}
		if revision != 0 {
			return res, &problem{409, "OPENING_NOT_ALLOWED", "Stok sudah mempunyai mutasi."}
		}
	case "ADJUSTMENT":
		if f.value("expected_stock_revision") != res.Revision {
			return res, &revisionConflict{res.Revision, res.Quantity}
		}
		value = f.value("counted_quantity")
	}
	before := res.Quantity
	var delta string
	// Cast through the exact quantity domain before writing an event or balance.
	err = r.tx.QueryRow(ctx, `WITH amounts AS (SELECT $1::text::numeric AS current,$2::text::numeric AS input),
		result AS (SELECT current, (CASE WHEN $3='RECEIPT' THEN current+input ELSE input END)::pos.qty AS final FROM amounts)
		SELECT trim_scale(final)::text,trim_scale(final-current)::text FROM result`, before, value, kind).Scan(&res.Quantity, &delta)
	if err != nil {
		return res, err
	}
	if kind == "ADJUSTMENT" && delta == "0" {
		return res, nil
	}
	if delta != "0" {
		var event string
		err = r.tx.QueryRow(ctx, `INSERT INTO pos.stock_events(kind,actor_id,reason) VALUES($1,$2,$3) RETURNING id::text`, kind, r.user.ID, f.value("reason")).Scan(&event)
		if err != nil {
			return res, err
		}
		_, err = r.tx.Exec(ctx, `INSERT INTO pos.stock_movements(event_id,stock_item_id,delta,balance_before,balance_after,base_unit)
			SELECT $1,id,$3::text::numeric,$4::text::numeric,$5::text::numeric,base_unit FROM pos.stock_items WHERE id=$2`, event, res.Item, delta, before, res.Quantity)
		if err != nil {
			return res, err
		}
		res.Event = &event
	}
	res.Changed = true
	err = r.tx.QueryRow(ctx, `UPDATE pos.stock_balances SET quantity=$2::text::numeric,revision=revision+1,
		opening_set_at=CASE WHEN $3='OPENING' THEN now() ELSE opening_set_at END,
		opening_set_by=CASE WHEN $3='OPENING' THEN $4::bigint ELSE opening_set_by END,updated_at=now()
		WHERE stock_item_id=$1 RETURNING revision::text,opening_set_at IS NOT NULL`, res.Item, res.Quantity, kind, r.user.ID).Scan(&res.Revision, &res.Opening)
	return res, err
}
