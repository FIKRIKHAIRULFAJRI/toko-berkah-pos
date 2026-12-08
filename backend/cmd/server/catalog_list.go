package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

type listResponse struct {
	Data       []json.RawMessage `json:"data"`
	Pagination struct {
		Limit int     `json:"limit"`
		Next  *string `json:"next_cursor"`
	} `json:"pagination"`
}
type catalogPage struct {
	filters       url.Values
	limit         int
	key, id       string
	scope, secret string
}

func (p catalogPage) sign(payload []byte) []byte {
	mac := hmac.New(sha256.New, []byte(p.secret))
	mac.Write([]byte(p.scope))
	mac.Write([]byte{0})
	mac.Write(payload)
	return mac.Sum(nil)
}
func (p catalogPage) cursor(key, id string) string {
	payload, _ := json.Marshal([2]string{key, id})
	return base64.RawURLEncoding.EncodeToString(append(p.sign(payload), payload...))
}
func page(r *catalogRequest, allowed ...string) (catalogPage, error) {
	q, err := url.ParseQuery(r.URL.RawQuery)
	p := catalogPage{filters: q, limit: 20, id: "0", secret: rawToken(r.Request)}
	if err != nil {
		return p, bad
	}
	for k, v := range q {
		if len(v) != 1 || v[0] == "" || strings.ContainsRune(v[0], 0) {
			return p, bad
		}
		switch k {
		case "cursor":
		case "limit":
			p.limit, err = strconv.Atoi(v[0])
			if err != nil || p.limit < 1 || p.limit > 100 {
				return p, bad
			}
		default:
			if !slices.Contains(allowed, k) {
				return p, bad
			}
		}
	}
	token := q.Get("cursor")
	q.Del("cursor")
	q.Del("limit")
	p.scope = "v1/" + r.URL.Path + "?" + q.Encode()
	if token != "" {
		b, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil || len(b) <= sha256.Size || !hmac.Equal(b[:sha256.Size], p.sign(b[sha256.Size:])) {
			return p, bad
		}
		var tuple [2]string
		if json.Unmarshal(b[sha256.Size:], &tuple) != nil || !positiveID(tuple[1]) {
			return p, bad
		}
		p.key, p.id = tuple[0], tuple[1]
	}
	return p, nil
}
func (p catalogPage) read(r *catalogRequest, query string, args ...any) (any, error) {
	rows, err := r.tx.Query(r.Context(), query, append(args, p.limit+1)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := listResponse{Data: []json.RawMessage{}}
	res.Pagination.Limit = p.limit
	var key, id string
	for rows.Next() {
		if len(res.Data) == p.limit {
			cursor := p.cursor(key, id)
			res.Pagination.Next = &cursor
			break
		}
		var row json.RawMessage
		if err := rows.Scan(&row, &key, &id); err != nil {
			return nil, err
		}
		res.Data = append(res.Data, row)
	}
	return res, rows.Err()
}
func boolFilter(s string) (any, error) {
	switch s {
	case "":
		return nil, nil
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return nil, bad
	}
}
func listProducts(r *catalogRequest) (any, error) {
	p, err := page(r, "q", "kind", "active")
	if err != nil {
		return nil, err
	}
	kind := p.filters.Get("kind")
	if kind != "" && kind != "REGULAR" && kind != "THREAD" {
		return nil, bad
	}
	active, err := boolFilter(p.filters.Get("active"))
	if err != nil {
		return nil, err
	}
	if r.user.Role != "MANAGER" {
		if active != nil {
			return nil, forbidden
		}
		active = true
	}
	return p.read(r, `SELECT `+productJSON+`,lower(p.name),p.id::text FROM pos.products p
		WHERE starts_with(lower(p.name),lower($1)) AND ($2::text='' OR p.kind=$2)
		AND ($3::boolean IS NULL OR p.is_active=$3) AND (lower(p.name),p.id)>($4,$5::bigint)
		ORDER BY lower(p.name),p.id LIMIT $6`, p.filters.Get("q"), kind, active, p.key, p.id)
}
func listStock(r *catalogRequest) (any, error) {
	p, err := page(r, "product_id", "out_of_stock")
	if err != nil {
		return nil, err
	}
	var product any
	if id := p.filters.Get("product_id"); id != "" {
		if !positiveID(id) {
			return nil, bad
		}
		product = id
	}
	out, err := boolFilter(p.filters.Get("out_of_stock"))
	if err != nil {
		return nil, err
	}
	return p.read(r, `SELECT `+itemJSON+`,'',i.id::text`+itemJoin+`WHERE ($1::bigint IS NULL OR i.product_id=$1)
		AND ($2::boolean IS NULL OR (b.quantity=0)=$2) AND i.id>$3 ORDER BY i.id LIMIT $4`, product, out, p.id)
}
func listMovements(r *catalogRequest) (any, error) {
	p, err := page(r, "date_from", "date_to", "kind")
	if err != nil {
		return nil, err
	}
	kind := p.filters.Get("kind")
	if !slices.Contains([]string{"", "OPENING", "RECEIPT", "ADJUSTMENT", "SALE", "SALE_REVERSAL"}, kind) {
		return nil, bad
	}
	from, to, err := p.dateRange(r.zone)
	if err != nil {
		return nil, err
	}
	var exists bool
	item := r.PathValue("item")
	if err := r.tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT FROM pos.stock_items WHERE id=$1)`, item).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, notFound
	}
	const timestamp = `to_char(e.occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')`
	return p.read(r, `SELECT jsonb_build_object('event_id',e.id::text,'kind',e.kind,'stock_item_id',m.stock_item_id::text,
		'delta',m.delta::text,'balance_before',m.balance_before::text,'balance_after',m.balance_after::text,
		'base_unit',m.base_unit,'reason',e.reason,'occurred_at',`+timestamp+`,'actor_id',e.actor_id::text,'sale_number',s.sale_number),
		`+timestamp+`,e.id::text FROM pos.stock_movements m JOIN pos.stock_events e ON e.id=m.event_id
		LEFT JOIN pos.sales s ON s.id=e.sale_id
		WHERE m.stock_item_id=$1 AND ($2::text='' OR e.kind=$2) AND ($3::timestamptz IS NULL OR e.occurred_at >= $3)
		AND ($4::timestamptz IS NULL OR e.occurred_at < $4)
		AND ($5::text='' OR (e.occurred_at,e.id)<(nullif($5,'')::timestamptz,$6::bigint))
		ORDER BY e.occurred_at DESC,e.id DESC LIMIT $7`, item, kind, from, to, p.key, p.id)
}

func (p catalogPage) dateRange(zoneName string) (from, to *time.Time, err error) {
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return nil, nil, err
	}
	for _, name := range []string{"date_from", "date_to"} {
		if s := p.filters.Get(name); s != "" {
			date, err := time.ParseInLocation(time.DateOnly, s, zone)
			if err != nil {
				return nil, nil, bad
			}
			if name == "date_from" {
				from = &date
			} else {
				end := date.AddDate(0, 0, 1)
				to = &end
			}
		}
	}
	if from != nil && to != nil && !from.Before(*to) {
		return nil, nil, bad
	}
	return from, to, nil
}
