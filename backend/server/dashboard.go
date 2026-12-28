package server

import (
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

const zeroStockSource = itemJoin + ` JOIN pos.products p ON p.id=i.product_id
	WHERE p.is_active AND p.archived_at IS NULL AND i.is_active AND b.quantity=0`
const dashboardStock = `(` + itemJSON + ` || jsonb_build_object('product_name',p.name))`

func dashboardOutOfStock(r *catalogRequest) (any, error) {
	p, err := page(r)
	if err != nil {
		return nil, err
	}
	return p.read(r, `SELECT `+dashboardStock+`,lower(p.name),i.id::text,count(*) OVER()`+zeroStockSource+`
		AND (lower(p.name),i.id)>($1,$2::bigint) ORDER BY lower(p.name),i.id LIMIT $3 OFFSET $4`, p.key, p.id)
}
func dashboard(r *catalogRequest) (any, error) {
	p, err := page(r, "date_from", "date_to")
	if err != nil {
		return nil, err
	}
	if r.URL.Query().Has("limit") || r.URL.Query().Has("cursor") || r.URL.Query().Has("page") {
		return nil, bad
	}
	custom := len(p.filters) > 0
	if custom && r.user.Role != "MANAGER" {
		return nil, forbidden
	}
	zone, err := time.LoadLocation(r.zone)
	if err != nil {
		return nil, err
	}
	today := time.Now().In(zone).Format(time.DateOnly)
	if !custom {
		p.filters.Set("date_from", today)
		p.filters.Set("date_to", today)
	}
	start, end, err := p.dateRange(r.zone)
	if err != nil || start == nil || end == nil {
		return nil, bad
	}
	if end.Sub(*start) > 366*24*time.Hour {
		return nil, &problem{400, "INVALID_REQUEST", "Rentang tanggal maksimal 366 hari."}
	}
	f := salesFilter{period: reportPeriod{p.filters.Get("date_from"), p.filters.Get("date_to"), r.zone}, start: *start, end: *end}
	var batch pgx.Batch
	batch.Queue(`SELECT count(*),coalesce(sum(s.total_idr),0)::text,
		count(*) FILTER(WHERE s.method='CASH'),coalesce(sum(s.total_idr) FILTER(WHERE s.method='CASH'),0)::text,
		count(*) FILTER(WHERE s.method='TRANSFER'),coalesce(sum(s.total_idr) FILTER(WHERE s.method='TRANSFER'),0)::text`+successful, f.args()...)
	batch.Queue(`SELECT jsonb_build_object('count',coalesce(max(hits),0),'items',coalesce(jsonb_agg(data ORDER BY created_at,id),'[]'))
		FROM (SELECT ` + saleSummary + ` AS data,count(*) OVER () AS hits,s.created_at,s.id
		FROM pos.sales s LEFT JOIN pos.sale_cancellations c ON c.sale_id=s.id
		WHERE s.method='TRANSFER' AND s.status='PENDING_CONFIRMATION' ORDER BY s.created_at,s.id LIMIT 5) q`)
	batch.Queue(`SELECT jsonb_build_object('count',coalesce(max(hits),0),'items',coalesce(jsonb_agg(data ORDER BY name,id),'[]'))
		FROM (SELECT ` + dashboardStock + ` AS data,count(*) OVER () AS hits,lower(p.name) AS name,i.id` + zeroStockSource + `
		ORDER BY lower(p.name),i.id LIMIT 5) q`)
	batch.Queue(`SELECT coalesce(jsonb_agg(data ORDER BY created_at DESC,id DESC),'[]')
		FROM (SELECT ` + saleSummary + ` AS data,s.created_at,s.id FROM pos.sales s LEFT JOIN pos.sale_cancellations c ON c.sale_id=s.id
		ORDER BY s.created_at DESC,s.id DESC LIMIT 5) q`)
	if r.user.Role == "MANAGER" {
		tf := f
		if !custom {
			tf.start = tf.start.AddDate(0, 0, -6)
		}
		batch.Queue(`WITH daily AS (
			SELECT (s.confirmed_at AT TIME ZONE $5)::date AS day,sum(s.total_idr) AS revenue`+successful+` GROUP BY 1
		) SELECT jsonb_agg(jsonb_build_object('date',to_char(d,'YYYY-MM-DD'),'revenue_idr',coalesce(revenue,0)::text) ORDER BY d)
		FROM generate_series(($1::timestamptz AT TIME ZONE $5)::date::timestamp,
			($2::timestamptz AT TIME ZONE $5)::date::timestamp-interval '1 day',interval '1 day') days(d)
		LEFT JOIN daily ON daily.day=d::date`, append(tf.args(), r.zone)...)
	}

	br := r.tx.SendBatch(r.Context(), &batch)
	defer br.Close()

	totals := summary{Period: f.period, ByMethod: []methodSummary{{Method: "CASH"}, {Method: "TRANSFER"}}}
	cash, transfer := &totals.ByMethod[0], &totals.ByMethod[1]
	if err := br.QueryRow().Scan(&totals.Count, &totals.Revenue, &cash.Count, &cash.Revenue, &transfer.Count, &transfer.Revenue); err != nil {
		return nil, err
	}
	var pending, out, recent, trend json.RawMessage
	if err := br.QueryRow().Scan(&pending); err != nil {
		return nil, err
	}
	if err := br.QueryRow().Scan(&out); err != nil {
		return nil, err
	}
	if err := br.QueryRow().Scan(&recent); err != nil {
		return nil, err
	}
	if r.user.Role == "MANAGER" {
		if err := br.QueryRow().Scan(&trend); err != nil {
			return nil, err
		}
	}
	if err := br.Close(); err != nil {
		return nil, err
	}
	return fields{"summary": totals, "pending_transfers": pending, "out_of_stock": out, "recent_sales": recent, "trend": trend}, nil
}
