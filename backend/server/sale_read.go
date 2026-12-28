package server

import (
	"errors"
	"net/url"
	"slices"

	"github.com/jackc/pgx/v5"
)

const saleCreated = `to_char(s.created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')`
const saleSummary = `jsonb_build_object('id',s.id::text,'sale_number',s.sale_number,'status',s.status,'method',s.method,
	'revision',s.revision,'total_idr',s.total_idr::text,'created_at',` + saleCreated + `,
	'confirmed_at',to_char(s.confirmed_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
	'cancelled_at',to_char(c.cancelled_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
	'sender_name',s.sender_name,
	'item_names',coalesce((SELECT jsonb_agg(i.product_name ORDER BY i.line_no) FROM pos.sale_items i WHERE i.sale_id=s.id),'[]'::jsonb))`

func listSales(r *catalogRequest) (any, error) {
	p, err := page(r, "sale_number", "status", "method", "date_from", "date_to")
	if err != nil {
		return nil, err
	}
	status, method := p.filters.Get("status"), p.filters.Get("method")
	if !slices.Contains([]string{"", "SUCCESS", "PENDING_CONFIRMATION", "CANCELLED"}, status) || !slices.Contains([]string{"", "CASH", "TRANSFER"}, method) {
		return nil, bad
	}
	from, to, err := p.dateRange(r.zone)
	if err != nil {
		return nil, err
	}
	return p.read(r, `SELECT `+saleSummary+`,`+saleCreated+`,s.id::text,count(*) OVER() FROM pos.sales s
		LEFT JOIN pos.sale_cancellations c ON c.sale_id=s.id
		WHERE ($1::text='' OR s.sale_number=$1) AND ($2::text='' OR s.status=$2) AND ($3::text='' OR s.method=$3)
		AND ($4::timestamptz IS NULL OR s.created_at >= $4) AND ($5::timestamptz IS NULL OR s.created_at < $5)
		AND ($6::text='' OR (s.created_at,s.id)<(nullif($6,'')::timestamptz,$7::bigint))
		ORDER BY s.created_at DESC,s.id DESC LIMIT $8 OFFSET $9`, p.filters.Get("sale_number"), status, method, from, to, p.key, p.id)
}
func saleDetail(r *catalogRequest) (any, error) {
	return r.jsonRow(`SELECT `+saleSummary+` || jsonb_build_object('created_by',s.created_by::text,
		'created_by_name',u.display_name,
		'cancellation',CASE WHEN c.sale_id IS NOT NULL THEN jsonb_build_object('previous_status',c.previous_status,
			'cancelled_by',c.cancelled_by::text,'canceller_name',c.canceller_name,'reason',c.reason,'returned_stock',
			(SELECT coalesce(jsonb_agg(jsonb_build_object('stock_item_id',m.stock_item_id::text,'quantity',m.delta::text,'base_unit',m.base_unit)
			ORDER BY m.stock_item_id),'[]') FROM pos.stock_events e JOIN pos.stock_movements m ON m.event_id=e.id
			WHERE e.sale_id=s.id AND e.kind='SALE_REVERSAL')) END,
		'payment',jsonb_build_object('sender_name',s.sender_name,'bank_reference',s.bank_reference,'bank_name',s.bank_name,
			'account_or_phone',s.account_or_phone,'confirmed_by',s.confirmed_by::text,'confirmer_name',s.confirmer_name),
		'items',(SELECT jsonb_agg(jsonb_build_object('id',i.id::text,'line_no',i.line_no,'kind',i.product_kind,
			'pricing_mode',p.pricing_mode,'product_id',i.product_id::text,'product_name',i.product_name,'sale_unit_id',i.sale_unit_id::text,
			'unit_label',i.sale_unit_label,'quantity',i.quantity_sold::text,'unit_price_idr',i.unit_price::text,
			'weighed_kg',trim_scale(i.weighed_kg)::text,'subtotal_idr',i.subtotal_idr::text,
			'stock_lines',(SELECT jsonb_agg(jsonb_build_object('stock_item_id',l.stock_item_id::text,'color_name',l.color_name,
				'sale_quantity',l.sale_quantity::text,'stock_factor',l.stock_factor::text,'stock_quantity',l.stock_quantity::text,'base_unit',l.base_unit)
				ORDER BY l.stock_item_id) FROM pos.sale_item_stock_lines l WHERE l.sale_item_id=i.id))
			ORDER BY i.line_no) FROM pos.sale_items i JOIN pos.products p ON p.id=i.product_id WHERE i.sale_id=s.id))
		FROM pos.sales s LEFT JOIN pos.sale_cancellations c ON c.sale_id=s.id
		JOIN pos.app_users u ON u.id=s.created_by WHERE s.id=$1`, r.PathValue("sale"))
}
func operationResult(r *catalogRequest) (any, error) {
	key := r.PathValue("key")
	q, err := url.ParseQuery(r.URL.RawQuery)
	if !uuidPattern.MatchString(key) || err != nil || len(q) != 1 || len(q["operation"]) != 1 {
		return nil, bad
	}
	op := q.Get("operation")
	switch op {
	case "SALE_CANCEL_SUCCESS":
		if r.user.Role != "MANAGER" {
			return nil, forbidden
		}
	case "SALE_CREATE", "SALE_UPDATE_ITEMS":
		if r.user.Role != "CASHIER" {
			return nil, &problem{403, "FORBIDDEN", "Operasi khusus Kasir."}
		}
	case "SALE_CONFIRM_TRANSFER", "SALE_CANCEL_PENDING_TRANSFER":
		if r.user.Role != "CASHIER" && r.user.Role != "MANAGER" {
			return nil, &problem{403, "FORBIDDEN", "Operasi khusus Kasir atau Pengelola."}
		}
	default:
		return nil, bad
	}
	res, err := r.jsonRow(`SELECT jsonb_build_object('operation',operation,'result',response_body) FROM pos.idempotency_records
		WHERE actor_id=$1 AND operation=$3 AND request_key=$2::text::uuid AND response_status IS NOT NULL`, r.user.ID, key, op)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &problem{404, "OPERATION_RESULT_NOT_FOUND", "Hasil operasi belum ditemukan."}
	}
	return res, err
}
