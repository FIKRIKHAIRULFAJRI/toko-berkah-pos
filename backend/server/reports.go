package server

import (
	"strings"
	"time"
)

type reportPeriod struct {
	From string `json:"date_from"`
	To   string `json:"date_to"`
	Zone string `json:"timezone"`
}
type salesFilter struct {
	period         reportPeriod
	start, end     time.Time
	method, sender string
}

func (f salesFilter) args() []any { return []any{f.start, f.end, f.method, f.sender} }

func reportFilter(r *catalogRequest, paged bool) (salesFilter, catalogPage, error) {
	p, err := page(r, "date_from", "date_to", "method", "sender_name")
	var f salesFilter
	if err != nil {
		return f, p, err
	}
	if !paged && (r.URL.Query().Has("limit") || r.URL.Query().Has("cursor") || r.URL.Query().Has("page")) {
		return f, p, bad
	}
	start, end, err := p.dateRange(r.zone)
	if err != nil || start == nil || end == nil {
		return f, p, bad
	}
	f.start, f.end = *start, *end
	f.period = reportPeriod{p.filters.Get("date_from"), p.filters.Get("date_to"), r.zone}
	f.method = p.filters.Get("method")
	f.sender = strings.TrimSpace(p.filters.Get("sender_name"))
	if f.method != "" && f.method != "CASH" && f.method != "TRANSFER" {
		return f, p, bad
	}
	if p.filters.Has("sender_name") && (f.sender == "" || f.method == "CASH") {
		return f, p, bad
	}
	return f, p, nil
}

// strpos treats '%' and '_' in a bank sender's name as literal characters.
const methodAndSender = ` AND ($3::text='' OR s.method=$3)
	AND ($4::text='' OR (s.method='TRANSFER' AND strpos(lower(s.sender_name),lower($4))>0))`
const successful = ` FROM pos.sales s WHERE s.status='SUCCESS' AND s.confirmed_at >= $1 AND s.confirmed_at < $2` + methodAndSender
const cancelled = ` FROM pos.sale_cancellations c JOIN pos.sales s ON s.id=c.sale_id
	WHERE c.previous_status='SUCCESS' AND c.cancelled_at >= $1 AND c.cancelled_at < $2` + methodAndSender

type methodSummary struct {
	Method  string `json:"method"`
	Count   int64  `json:"sales_count"`
	Revenue string `json:"revenue_idr"`
}
type summary struct {
	Period   reportPeriod    `json:"period"`
	Count    int64           `json:"sales_count"`
	Revenue  string          `json:"revenue_idr"`
	ByMethod []methodSummary `json:"by_method"`
}

func salesSummary(r *catalogRequest, f salesFilter) (summary, error) {
	result := summary{Period: f.period, ByMethod: []methodSummary{{Method: "CASH"}, {Method: "TRANSFER"}}}
	cash, transfer := &result.ByMethod[0], &result.ByMethod[1]
	err := r.tx.QueryRow(r.Context(), `SELECT count(*),coalesce(sum(s.total_idr),0)::text,
		count(*) FILTER(WHERE s.method='CASH'),coalesce(sum(s.total_idr) FILTER(WHERE s.method='CASH'),0)::text,
		count(*) FILTER(WHERE s.method='TRANSFER'),coalesce(sum(s.total_idr) FILTER(WHERE s.method='TRANSFER'),0)::text`+successful,
		f.args()...).Scan(&result.Count, &result.Revenue, &cash.Count, &cash.Revenue, &transfer.Count, &transfer.Revenue)
	return result, err
}
func reportSummary(r *catalogRequest) (any, error) {
	f, _, err := reportFilter(r, false)
	if err != nil {
		return nil, err
	}
	return salesSummary(r, f)
}

const reportSalesRows = `SELECT s.id AS sort_id,s.confirmed_at AS sort_time,s.id::text AS id,s.sale_number,
	to_char(s.confirmed_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS confirmed_at,
	s.method,s.sender_name,s.confirmer_name,s.total_idr::text` + successful
const cancellationRows = `SELECT s.id AS sort_id,c.cancelled_at AS sort_time,s.id::text AS sale_id,s.sale_number,
	to_char(c.cancelled_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS cancelled_at,
	s.method,s.total_idr::text AS original_total_idr,c.reason,c.canceller_name` + cancelled

func datedReport(r *catalogRequest, source string) (any, error) {
	f, p, err := reportFilter(r, true)
	if err != nil {
		return nil, err
	}
	return p.read(r, `SELECT to_jsonb(d)-'sort_id'-'sort_time',
		to_char(sort_time AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),sort_id::text,count(*) OVER() FROM (`+source+`) d
		WHERE ($5::text='' OR (sort_time,sort_id)<(nullif($5,'')::timestamptz,$6::bigint))
		ORDER BY sort_time DESC,sort_id DESC LIMIT $7 OFFSET $8`, append(f.args(), p.key, p.id)...)
}
func reportTransactions(r *catalogRequest) (any, error)  { return datedReport(r, reportSalesRows) }
func reportCancellations(r *catalogRequest) (any, error) { return datedReport(r, cancellationRows) }
func reportProducts(r *catalogRequest) (any, error) {
	f, p, err := reportFilter(r, true)
	if err != nil {
		return nil, err
	}
	return p.read(r, `WITH selected AS (SELECT s.id,s.confirmed_at`+successful+`), grouped AS (
		SELECT DISTINCT ON(i.product_id,i.sale_unit_label) i.product_id,i.product_name,i.product_kind AS kind,p.pricing_mode,i.sale_unit_label AS unit_label,
			trim_scale(sum(i.quantity_sold) OVER product_unit)::text AS quantity,(sum(i.subtotal_idr) OVER product_unit)::text AS revenue_idr
		FROM selected s JOIN pos.sale_items i ON i.sale_id=s.id JOIN pos.products p ON p.id=i.product_id
		WHERE (i.product_id,i.sale_unit_label)>($5::bigint,$6::text)
		WINDOW product_unit AS (PARTITION BY i.product_id,i.sale_unit_label)
		ORDER BY i.product_id,i.sale_unit_label,s.confirmed_at DESC,s.id DESC,i.line_no DESC
	) SELECT to_jsonb(g)||jsonb_build_object('product_id',product_id::text),unit_label,product_id::text,count(*) OVER()
	FROM grouped g ORDER BY product_id,unit_label LIMIT $7 OFFSET $8`, append(f.args(), p.id, p.key)...)
}
