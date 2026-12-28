package server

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
		Limit      int     `json:"limit"`
		Page       int     `json:"page"`
		Total      int64   `json:"total"`
		TotalPages int     `json:"total_pages"`
		Next       *string `json:"next_cursor"`
	} `json:"pagination"`
}
type catalogPage struct {
	filters       url.Values
	limit, page   int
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
	p := catalogPage{filters: q, limit: 20, page: 1, id: "0", secret: rawToken(r.Request)}
	if err != nil {
		return p, bad
	}
	if q.Has("cursor") && q.Has("page") {
		return p, bad
	}
	for k, v := range q {
		if len(v) != 1 || v[0] == "" || strings.ContainsRune(v[0], 0) {
			return p, bad
		}
		switch k {
		case "cursor":
		case "page":
			p.page, err = strconv.Atoi(v[0])
			if err != nil || p.page < 1 || p.page > 100000 {
				return p, bad
			}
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
	q.Del("page")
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
func (p catalogPage) offset() int {
	if p.page < 2 {
		return 0
	}
	return (p.page - 1) * p.limit
}
func (p catalogPage) read(r *catalogRequest, query string, args ...any) (any, error) {
	params := append(append([]any{}, args...), p.limit+1, p.offset())
	rows, err := r.tx.Query(r.Context(), query, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := listResponse{Data: []json.RawMessage{}}
	res.Pagination.Limit = p.limit
	res.Pagination.Page = p.page
	var total int64
	var key, id string
	for rows.Next() {
		if len(res.Data) == p.limit {
			cursor := p.cursor(key, id)
			res.Pagination.Next = &cursor
			break
		}
		var row json.RawMessage
		if err := rows.Scan(&row, &key, &id, &total); err != nil {
			return nil, err
		}
		res.Data = append(res.Data, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(res.Data) == 0 && p.page > 1 {
		// Window counts need at least one row, so read the total from the first page.
		rows.Close()
		fallback := append(append([]any{}, args...), 1, 0)
		first, err := r.tx.Query(r.Context(), query, fallback...)
		if err != nil {
			return nil, err
		}
		defer first.Close()
		if first.Next() {
			var row json.RawMessage
			if err := first.Scan(&row, &key, &id, &total); err != nil {
				return nil, err
			}
		}
		if err := first.Err(); err != nil {
			return nil, err
		}
	}
	res.Pagination.Total = total
	if total > 0 {
		res.Pagination.TotalPages = int((total + int64(p.limit) - 1) / int64(p.limit))
	}
	return res, nil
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
	deleteInfo := ""
	if r.user.Role == "MANAGER" {
		deleteInfo = ` || jsonb_build_object('delete_reason',` + deleteReason + `,
			'delete_mode',CASE WHEN ` + productHistory + ` THEN 'ARCHIVE' ELSE 'DELETE' END,
			'sale_unit_label',(SELECT u.label FROM pos.product_sale_units u WHERE u.product_id=p.id
				ORDER BY u.is_active DESC,u.id LIMIT 1),
			'sale_unit_price_idr',(SELECT u.price::text FROM pos.product_sale_units u WHERE u.product_id=p.id
				ORDER BY u.is_active DESC,u.id LIMIT 1))`
	} else {
		deleteInfo = ` || jsonb_build_object('sale_unit_label',(SELECT u.label FROM pos.product_sale_units u
			WHERE u.product_id=p.id AND u.is_active ORDER BY u.id LIMIT 1),
			'sale_unit_factor',(SELECT u.stock_factor::text FROM pos.product_sale_units u
			WHERE u.product_id=p.id AND u.is_active ORDER BY u.id LIMIT 1),
			'has_stock',EXISTS(SELECT FROM pos.stock_items i JOIN pos.stock_balances b ON b.stock_item_id=i.id
			WHERE i.product_id=p.id AND i.is_active AND b.quantity>0))`
	}
	return p.read(r, `SELECT `+productJSON+deleteInfo+` || jsonb_build_object(
		'sale_unit_count',(SELECT count(*) FROM pos.product_sale_units u WHERE u.product_id=p.id AND u.is_active),
		'price_from_idr',(SELECT min(u.price)::text FROM pos.product_sale_units u WHERE u.product_id=p.id AND u.is_active),
		'price_to_idr',(SELECT max(u.price)::text FROM pos.product_sale_units u WHERE u.product_id=p.id AND u.is_active),
		'stock_item_count',(SELECT count(*) FROM pos.stock_items i WHERE i.product_id=p.id AND i.is_active),
		'base_unit',(SELECT CASE WHEN count(DISTINCT i.base_unit)=1 THEN min(i.base_unit) END
			FROM pos.stock_items i WHERE i.product_id=p.id AND i.is_active),
		'stock_total',(SELECT CASE WHEN count(DISTINCT i.base_unit)<=1
			THEN trim_scale(sum(b.quantity))::text END
			FROM pos.stock_items i JOIN pos.stock_balances b ON b.stock_item_id=i.id
			WHERE i.product_id=p.id AND i.is_active)
		),lower(p.name),p.id::text,count(*) OVER() FROM pos.products p
		WHERE p.archived_at IS NULL AND ($1='' OR strpos(lower(p.name),lower($1))>0) AND ($2::text='' OR p.kind=$2)
		AND ($3::boolean IS NULL OR p.is_active=$3) AND (lower(p.name),p.id)>($4,$5::bigint)
		ORDER BY lower(p.name),p.id LIMIT $6 OFFSET $7`, p.filters.Get("q"), kind, active, p.key, p.id)
}
func listStock(r *catalogRequest) (any, error) {
	p, err := page(r, "product_id", "out_of_stock", "q")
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
	return p.read(r, `SELECT `+itemJSON+` || jsonb_build_object('product_name',p.name,'product_is_active',p.is_active,
		'latest_movement',(SELECT jsonb_build_object('kind',e.kind,'delta',m.delta::text,'base_unit',m.base_unit,
			'reason',e.reason,'sale_number',s.sale_number)
			FROM pos.stock_movements m JOIN pos.stock_events e ON e.id=m.event_id
			LEFT JOIN pos.sales s ON s.id=e.sale_id WHERE m.stock_item_id=i.id
			ORDER BY e.occurred_at DESC,e.id DESC LIMIT 1)),'',i.id::text,count(*) OVER()`+itemJoin+`
		JOIN pos.products p ON p.id=i.product_id
		WHERE p.archived_at IS NULL AND ($1::bigint IS NULL OR i.product_id=$1) AND ($2::boolean IS NULL OR (b.quantity=0)=$2)
		AND ($3='' OR strpos(lower(p.name),lower($3))>0 OR strpos(lower(i.color_name),lower($3))>0)
		AND i.id>$4 ORDER BY i.id LIMIT $5 OFFSET $6`, product, out, p.filters.Get("q"), p.id)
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
	item := r.PathValue("item")
	const timestamp = `to_char(e.occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')`
	cursorKey, cursorEvent, cursorItem := p.key, p.id, "0"
	keySQL, idSQL := timestamp, "e.id::text"
	if item != "" {
		var exists bool
		if err := r.tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT FROM pos.stock_items WHERE id=$1)`, item).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, notFound
		}
	} else {
		// One sale event may contain movements for multiple stock items.
		keySQL, idSQL = timestamp+` || '/' || e.id::text`, "m.stock_item_id::text"
		if p.key != "" {
			cursorKey, cursorEvent, _ = strings.Cut(p.key, "/")
			cursorItem = p.id
		}
	}
	return p.read(r, `SELECT jsonb_build_object('event_id',e.id::text,'kind',e.kind,'stock_item_id',m.stock_item_id::text,
		'product_name',p.name,'color_name',i.color_name,
		'delta',m.delta::text,'balance_before',m.balance_before::text,'balance_after',m.balance_after::text,
		'base_unit',m.base_unit,'reason',e.reason,'occurred_at',`+timestamp+`,'actor_id',e.actor_id::text,'sale_number',s.sale_number),
		`+keySQL+`,`+idSQL+`,count(*) OVER() FROM pos.stock_movements m JOIN pos.stock_events e ON e.id=m.event_id
		JOIN pos.stock_items i ON i.id=m.stock_item_id JOIN pos.products p ON p.id=i.product_id
		LEFT JOIN pos.sales s ON s.id=e.sale_id
		WHERE ($1::text='' OR m.stock_item_id=nullif($1,'')::bigint) AND ($2::text='' OR e.kind=$2) AND ($3::timestamptz IS NULL OR e.occurred_at >= $3)
		AND ($4::timestamptz IS NULL OR e.occurred_at < $4)
		AND ($5::text='' OR (e.occurred_at,e.id,m.stock_item_id)<(nullif($5,'')::timestamptz,$6::bigint,$7::bigint))
		ORDER BY e.occurred_at DESC,e.id DESC,m.stock_item_id DESC LIMIT $8 OFFSET $9`, item, kind, from, to, cursorKey, cursorEvent, cursorItem)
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
