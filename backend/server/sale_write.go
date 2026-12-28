package server

import (
	"encoding/json"
	"strconv"
)

type saleResult struct {
	ID       string `json:"id"`
	Number   string `json:"sale_number"`
	Method   string `json:"method"`
	Status   string `json:"status"`
	Revision int    `json:"revision"`
	Total    string `json:"total_idr"`
}

func createSale(r *catalogRequest) (any, error) {
	key := r.Header.Get("Idempotency-Key")
	if !uuidPattern.MatchString(key) {
		return nil, bad
	}
	var in struct {
		Method string     `json:"method"`
		Items  []cartItem `json:"items"`
		Total  string     `json:"expected_total_idr"`
	}
	if err := decode(r.w, r.Request, &in); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	body, err := claimOperation(r, "SALE_CREATE", key, payload)
	if err != nil {
		return nil, err
	}
	var result saleResult
	if body != nil {
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
		r.location = "/api/v1/sales/" + result.ID
		return body, nil
	}
	if in.Method != "CASH" && in.Method != "TRANSFER" {
		return nil, invalid
	}
	c, err := reviewedCart(r, in.Items, in.Total)
	if err != nil {
		return nil, err
	}
	if in.Method == "CASH" && len(c.shortages) > 0 {
		return nil, conflict("INSUFFICIENT_STOCK", "Stok tidak cukup untuk menyelesaikan penjualan.", fields{"shortages": c.shortages})
	}
	result, err = insertSale(r, c, in.Method)
	if err != nil {
		return nil, err
	}
	var event *string
	if in.Method == "CASH" {
		id, err := debitSale(r, c, result.ID)
		if err != nil {
			return nil, err
		}
		event = &id
	}
	r.location = "/api/v1/sales/" + result.ID
	return result, finishSaleOperation(r, "SALE_CREATE", key, result, event)
}

func finishSaleOperation(r *catalogRequest, op, key string, result saleResult, event *string) error {
	body, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = r.tx.Exec(r.Context(), `UPDATE pos.idempotency_records SET response_status=$3,response_body=$4,sale_id=$5,stock_event_id=$6
		WHERE actor_id=$1 AND operation=$7 AND request_key=$2::text::uuid`, r.user.ID, key, r.status, body, result.ID, event, op)
	return err
}
func reviewedCart(r *catalogRequest, items []cartItem, expected string) (cart, error) {
	total, err := strconv.ParseUint(expected, 10, 64)
	if err != nil || total == 0 || total > 999999999999999 {
		return cart{}, invalid
	}
	if err := validateItems(items, true); err != nil {
		return cart{}, err
	}
	if err := lockCart(r, items); err != nil {
		return cart{}, err
	}
	c, err := calculateCart(r, items)
	if err == nil && c.Total != strconv.FormatUint(total, 10) {
		return c, conflict("TOTAL_CHANGED", "Total penjualan berubah.", fields{"current_total_idr": c.Total})
	}
	return c, err
}
func insertSale(r *catalogRequest, c cart, method string) (saleResult, error) {
	ctx := r.Context()
	var result saleResult
	err := r.tx.QueryRow(ctx, `WITH allocated AS (SELECT nextval('pos.sales_id_seq') AS id)
		INSERT INTO pos.sales(id,sale_number,method,status,total_idr,created_by,confirmed_by,confirmer_name,confirmed_at)
		OVERRIDING SYSTEM VALUE SELECT id,'TB-'||id,$4::text,CASE WHEN $4='CASH' THEN 'SUCCESS' ELSE 'PENDING_CONFIRMATION' END,
			$1,$2,CASE WHEN $4='CASH' THEN $2::bigint END,CASE WHEN $4='CASH' THEN $3::text END,
			CASE WHEN $4='CASH' THEN statement_timestamp() END FROM allocated
		RETURNING id::text,sale_number,method,status,revision,total_idr::text`, c.Total, r.user.ID, r.user.DisplayName, method).
		Scan(&result.ID, &result.Number, &result.Method, &result.Status, &result.Revision, &result.Total)
	if err != nil {
		return result, err
	}
	return result, insertLines(r, result.ID, c.Lines)
}
func insertLines(r *catalogRequest, sale string, lines []saleLine) error {
	ctx := r.Context()
	for _, line := range lines {
		var lineID string
		err := r.tx.QueryRow(ctx, `INSERT INTO pos.sale_items(sale_id,line_no,product_kind,product_id,product_name,sale_unit_id,sale_unit_label,quantity_sold,unit_price,subtotal_idr,weighed_kg)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8::text::numeric,$9::text::numeric,$10,$11::text::numeric) RETURNING id::text`,
			sale, line.No, line.Kind, line.Product, line.Name, line.Unit, line.Label, line.Quantity, line.Price, line.Subtotal, line.WeighedKg).Scan(&lineID)
		if err != nil {
			return err
		}
		for _, stock := range line.Stock {
			_, err := r.tx.Exec(ctx, `INSERT INTO pos.sale_item_stock_lines(sale_item_id,product_id,stock_item_id,base_unit,color_name,sale_quantity,stock_factor,stock_quantity)
				VALUES($1,$2,$3,$4,$5,$6::text::numeric,$7::text::numeric,$8::text::numeric)`,
				lineID, line.Product, stock.Item, stock.Base, stock.Color, stock.Quantity, stock.Factor, stock.Required)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func debitSale(r *catalogRequest, c cart, sale string) (string, error) {
	ctx := r.Context()
	var event string
	err := r.tx.QueryRow(ctx, `INSERT INTO pos.stock_events(kind,actor_id,sale_id) VALUES('SALE',$1,$2) RETURNING id::text`, r.user.ID, sale).Scan(&event)
	if err != nil {
		return "", err
	}
	for _, need := range c.Needs {
		_, err := r.tx.Exec(ctx, `WITH balance AS (
			UPDATE pos.stock_balances SET quantity=quantity-$2::text::numeric,revision=revision+1,updated_at=now()
			WHERE stock_item_id=$1 RETURNING stock_item_id,quantity
		) INSERT INTO pos.stock_movements(event_id,stock_item_id,delta,balance_before,balance_after,base_unit)
			SELECT $3,stock_item_id,-($2::text::numeric),quantity+$2::text::numeric,quantity,$4 FROM balance`,
			need.Item, need.Required, event, need.Base)
		if err != nil {
			return "", err
		}
	}
	return event, nil
}
