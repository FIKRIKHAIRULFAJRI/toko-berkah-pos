package main

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

func getSale(r *catalogRequest, lock bool) (saleResult, error) {
	query := `SELECT id::text,sale_number,method,status,revision,total_idr::text FROM pos.sales WHERE id=$1`
	if lock {
		query += " FOR NO KEY UPDATE"
	}
	var s saleResult
	err := r.tx.QueryRow(r.Context(), query, r.PathValue("sale")).Scan(&s.ID, &s.Number, &s.Method, &s.Status, &s.Revision, &s.Total)
	return s, err
}
func canChange(s saleResult, revision int, status string) error {
	if revision <= 0 {
		return invalid
	}
	if s.Revision != revision {
		return &problem{409, "REVISION_CONFLICT", "Revisi transaksi sudah berubah."}
	}
	if s.Status != status {
		return &problem{409, "INVALID_STATUS_TRANSITION", "Status transaksi tidak mengizinkan operasi ini."}
	}
	return nil
}

// The claim, locked state transition, optional stock event and replay result
// all live in the route's transaction. Replay precedes state/revision checks.
func changeSale[T any](op string, action func(*catalogRequest, saleResult, T) (*string, error)) catalogAction {
	return func(r *catalogRequest) (any, error) {
		key := r.Header.Get("Idempotency-Key")
		if !uuidPattern.MatchString(key) {
			return nil, bad
		}
		var in T
		if err := decode(r.w, r.Request, &in); err != nil {
			return nil, err
		}
		payload, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body, err := claimOperation(r, op, key, payload)
		if err != nil || body != nil {
			return body, err
		}
		before, err := getSale(r, true)
		if err != nil {
			return nil, err
		}
		event, err := action(r, before, in)
		if err != nil {
			return nil, err
		}
		after, err := getSale(r, false)
		if err != nil {
			return nil, err
		}
		return after, finishSaleOperation(r, op, key, after, event)
	}
}

type correction struct {
	Revision int        `json:"revision"`
	Items    []cartItem `json:"items"`
	Total    string     `json:"expected_total_idr"`
}

func correctTransfer(r *catalogRequest, s saleResult, in correction) (*string, error) {
	if err := canChange(s, in.Revision, "PENDING_CONFIRMATION"); err != nil {
		return nil, err
	}
	c, err := reviewedCart(r, in.Items, in.Total)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	if _, err := r.tx.Exec(ctx, `DELETE FROM pos.sale_item_stock_lines l USING pos.sale_items i WHERE l.sale_item_id=i.id AND i.sale_id=$1`, s.ID); err != nil {
		return nil, err
	}
	if _, err := r.tx.Exec(ctx, `DELETE FROM pos.sale_items WHERE sale_id=$1`, s.ID); err != nil {
		return nil, err
	}
	if err := insertLines(r, s.ID, c.Lines); err != nil {
		return nil, err
	}
	_, err = r.tx.Exec(ctx, `UPDATE pos.sales SET total_idr=$2,revision=revision+1,updated_at=statement_timestamp() WHERE id=$1`, s.ID, c.Total)
	return nil, err
}
func textValue(value string, max int) (string, error) {
	s := strings.TrimSpace(value)
	if s == "" || utf8.RuneCountInString(s) > max || strings.ContainsRune(s, 0) {
		return "", invalid
	}
	return s, nil
}

type confirmation struct {
	Revision  int    `json:"revision"`
	Sender    string `json:"sender_name"`
	Reference string `json:"bank_reference"`
}

func confirmTransfer(r *catalogRequest, s saleResult, in confirmation) (*string, error) {
	if err := canChange(s, in.Revision, "PENDING_CONFIRMATION"); err != nil {
		return nil, err
	}
	sender, err := textValue(in.Sender, 160)
	if err != nil {
		return nil, err
	}
	ref, err := textValue(in.Reference, 120)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	// Claim the reference before stock locks; a later shortage also rolls this back.
	_, err = r.tx.Exec(ctx, `UPDATE pos.sales SET status='SUCCESS',revision=revision+1,sender_name=$2,bank_reference=$3,
		confirmed_by=$4,confirmer_name=$5,confirmed_at=statement_timestamp(),updated_at=statement_timestamp() WHERE id=$1`, s.ID, sender, ref, r.user.ID, r.user.DisplayName)
	if err != nil {
		return nil, err
	}
	const requirements = `SELECT l.stock_item_id,l.base_unit,sum(l.stock_quantity) AS required
		FROM pos.sale_item_stock_lines l JOIN pos.sale_items i ON i.id=l.sale_item_id WHERE i.sale_id=$1 GROUP BY l.stock_item_id,l.base_unit`
	rows, err := r.tx.Query(ctx, `SELECT b.stock_item_id::text,n.base_unit,trim_scale(n.required)::text,b.quantity::text,b.quantity<n.required
		FROM (`+requirements+`) n JOIN pos.stock_balances b USING(stock_item_id) ORDER BY b.stock_item_id FOR UPDATE OF b`, s.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var c cart
	for rows.Next() {
		var n requirement
		var short bool
		if err := rows.Scan(&n.Item, &n.Base, &n.Required, &n.Available, &short); err != nil {
			return nil, err
		}
		c.Needs = append(c.Needs, n)
		if short {
			c.shortages = append(c.shortages, n)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(c.shortages) > 0 {
		return nil, conflict("INSUFFICIENT_STOCK", "Stok tidak cukup untuk konfirmasi.", fields{"sale_status": s.Status, "shortages": c.shortages})
	}
	event, err := debitSale(r, c, s.ID)
	return &event, err
}

type pendingCancellation struct {
	Revision int     `json:"revision"`
	Reason   *string `json:"reason,omitempty"`
}

func cancelPending(r *catalogRequest, s saleResult, in pendingCancellation) (*string, error) {
	if err := canChange(s, in.Revision, "PENDING_CONFIRMATION"); err != nil {
		return nil, err
	}
	if in.Reason != nil {
		reason, err := textValue(*in.Reason, 500)
		if err != nil {
			return nil, err
		}
		in.Reason = &reason
	}
	return nil, recordCancellation(r, s, in.Reason)
}
func recordCancellation(r *catalogRequest, s saleResult, reason *string) error {
	_, err := r.tx.Exec(r.Context(), `WITH cancelled AS (
		UPDATE pos.sales SET status='CANCELLED',revision=revision+1,updated_at=statement_timestamp() WHERE id=$1 RETURNING id)
		INSERT INTO pos.sale_cancellations(sale_id,previous_status,cancelled_by,canceller_name,reason)
		SELECT id,$2,$3,$4,$5 FROM cancelled`, s.ID, s.Status, r.user.ID, r.user.DisplayName, reason)
	return err
}

type stockReturn struct {
	Item     string `json:"stock_item_id"`
	Quantity string `json:"quantity"`
}
type successCancellation struct {
	Revision int           `json:"revision"`
	Reason   string        `json:"reason"`
	Returns  []stockReturn `json:"returned_stock"`
}

func cancelSuccess(r *catalogRequest, s saleResult, in successCancellation) (*string, error) {
	if err := canChange(s, in.Revision, "SUCCESS"); err != nil {
		return nil, err
	}
	reason, err := textValue(in.Reason, 500)
	if err != nil || in.Returns == nil {
		return nil, invalid
	}
	seen := map[string]bool{}
	for i := range in.Returns {
		line := &in.Returns[i]
		if !positiveID(line.Item) || seen[line.Item] || !normalizePositive(&line.Quantity) {
			return nil, invalid
		}
		seen[line.Item] = true
	}
	ctx := r.Context()
	// Join against original debits, not the current catalog. Lock valid returns
	// in numeric ID order and reject the entire operation if any line is absent.
	payload, err := json.Marshal(in.Returns)
	if err != nil {
		return nil, err
	}
	rows, err := r.tx.Query(ctx, `SELECT b.stock_item_id::text,m.base_unit,x.quantity::text
		FROM jsonb_to_recordset($2::jsonb) AS x(stock_item_id bigint,quantity numeric)
		JOIN pos.stock_events e ON e.sale_id=$1 AND e.kind='SALE'
		JOIN pos.stock_movements m ON m.event_id=e.id AND m.stock_item_id=x.stock_item_id AND x.quantity<=-m.delta
		JOIN pos.stock_balances b ON b.stock_item_id=m.stock_item_id ORDER BY b.stock_item_id FOR UPDATE OF b`, s.ID, payload)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type returnedItem struct{ id, base, quantity string }
	var returned []returnedItem
	for rows.Next() {
		var item returnedItem
		if err := rows.Scan(&item.id, &item.base, &item.quantity); err != nil {
			return nil, err
		}
		returned = append(returned, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(returned) != len(in.Returns) {
		return nil, invalid
	}
	if err := recordCancellation(r, s, &reason); err != nil {
		return nil, err
	}
	var event string
	err = r.tx.QueryRow(ctx, `INSERT INTO pos.stock_events(kind,sale_id,actor_id,reason) VALUES('SALE_REVERSAL',$1,$2,$3) RETURNING id::text`, s.ID, r.user.ID, reason).Scan(&event)
	if err != nil {
		return nil, err
	}
	for _, item := range returned {
		_, err := r.tx.Exec(ctx, `WITH balance AS (
			UPDATE pos.stock_balances SET quantity=quantity+$2::text::numeric,revision=revision+1,updated_at=statement_timestamp()
			WHERE stock_item_id=$1 RETURNING stock_item_id,quantity)
			INSERT INTO pos.stock_movements(event_id,stock_item_id,delta,balance_before,balance_after,base_unit)
			SELECT $3,stock_item_id,$2::text::numeric,quantity-$2::text::numeric,quantity,$4 FROM balance`, item.id, item.quantity, event, item.base)
		if err != nil {
			return nil, err
		}
	}
	return &event, nil
}
