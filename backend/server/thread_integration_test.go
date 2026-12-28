package server

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"toko-berkah-pos/backend/internal/accounts"
)

func TestThreadCash(t *testing.T) {
	dsn := os.Getenv("POS_THREAD_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires a disposable database migrated through 004")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid database URL")
	}
	defer pool.Close()
	var runtime bool
	err = pool.QueryRow(ctx, `SELECT current_user='pos_runtime' AND current_setting('server_version_num')::int/10000=17
		AND NOT has_schema_privilege(current_user,'pos','CREATE')`).Scan(&runtime)
	if err != nil || !runtime {
		t.Fatal("requires non-owner pos_runtime on PostgreSQL 17", err)
	}
	password := rand.Text()
	if err := accounts.Bootstrap(ctx, pool, accounts.Input{Username: "owner", DisplayName: "Pemilik", Password: password}); err != nil {
		t.Fatal(err)
	}
	handler := routes(pool, config{origin: "https://pos.test", timezone: "Asia/Jakarta"})
	owner, cash := inventoryClient{handler: handler}, inventoryClient{handler: handler}
	owner.login(t, "owner", password)
	owner.call(t, "POST", "users", fields{"username": "cash", "display_name": "Kasir", "role": "CASHIER", "password": password}, "", 201)
	cash.login(t, "cash", password)
	create := func(path string, data fields) string {
		t.Helper()
		r, _ := owner.call(t, "POST", path, data, "", 201)
		return r.object(t)["id"].(string)
	}
	product := create("products", fields{"name": "Benang", "kind": "THREAD"})
	path := "products/" + product
	white := create(path+"/stock-items", fields{"color_name": "Putih", "base_unit": "g"})
	black := create(path+"/stock-items", fields{"color_name": "Hitam", "base_unit": "g"})
	other := create("products", fields{"name": "Benang lain", "kind": "THREAD"})
	foreign := create("products/"+other+"/stock-items", fields{"color_name": "Putih", "base_unit": "g"})
	regular := create("products", fields{"name": "Jarum", "kind": "REGULAR"})
	needle := create("products/"+regular+"/stock-items", fields{"base_unit": "pcs"})
	unit := create("products/"+regular+"/sale-units", fields{"label": "pcs", "price_idr": "1000", "stock_factor": "1"})
	for _, id := range []string{product, regular, other} {
		owner.call(t, "PATCH", "products/"+id, fields{"is_active": true}, "", 200)
	}
	for id, q := range map[string]string{white: "1000", black: "1000", needle: "10"} {
		owner.call(t, "POST", "stock-items/"+id+"/opening", fields{"quantity": q}, stockKey(), 200)
	}
	color := func(id, weight string) fields {
		return fields{"stock_item_id": id, "weight": weight, "stock_factor": "1000", "expected_stock_unit": "g"}
	}
	thread := func(label, price string, colors ...fields) fields {
		return fields{"kind": "THREAD", "product_id": product, "unit_label": label, "unit_price_idr": price, "colors": colors}
	}
	preview := func(item fields, status int) inventoryResponse {
		t.Helper()
		r, _ := cash.call(t, "POST", "sales/preview", fields{"items": []fields{item}}, "", status)
		return r
	}
	assertState := func(sales, movements int, quantities ...string) {
		t.Helper()
		var s, m, claims int
		err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pos.sales),(SELECT count(*) FROM pos.stock_movements m JOIN pos.stock_events e ON e.id=m.event_id WHERE e.kind='SALE'),
			(SELECT count(*) FROM pos.idempotency_records WHERE operation='SALE_CREATE')`).Scan(&s, &m, &claims)
		if err != nil || s != sales || m != movements || claims != sales {
			t.Fatalf("sales=%d movements=%d claims=%d err=%v", s, m, claims, err)
		}
		for i, id := range []string{white, black, needle} {
			var q string
			err := pool.QueryRow(ctx, `SELECT quantity::text FROM pos.stock_balances WHERE stock_item_id=$1`, id).Scan(&q)
			if err != nil || q != quantities[i] {
				t.Fatalf("item %s balance=%s want=%s err=%v", id, q, quantities[i], err)
			}
		}
	}
	// With equal units the factor defaults to one. Round the two half-rupiah
	// weights once together, not once per color.
	w, b := color(white, "0.5"), color(black, "0.5")
	delete(w, "stock_factor")
	b["stock_factor"] = "1"
	same := preview(thread(" G ", "1", w, b), 200).object(t)
	if same["total_idr"] != "1" || len(same["stock_requirements"].([]any)) != 2 {
		t.Fatal(same)
	}
	preview(thread("kg", "80000", w), 422)
	preview(thread("g", "80000", color(white, "0.5")), 422)
	preview(thread("kg", "80000", color(white, "0.5"), color(white, "0.25")), 422)
	preview(thread("kg", "80000", color(white, "0.5"), color(foreign, "0.25")), 422)
	for _, factor := range []string{"0", "-1", "0.000001", "999999999999"} {
		entry := color(white, "2.000001")
		entry["stock_factor"] = factor
		preview(thread("kg", "80000", entry), 422)
	}
	stale := color(white, "0.5")
	stale["expected_stock_unit"] = "kg"
	if r := preview(thread("kg", "80000", stale), 409); r.Code != "STOCK_UNIT_CHANGED" || r.Context["current_stock_unit"] != "g" {
		t.Fatal(r)
	}

	item := thread("kg", "80000", color(white, "0.5"), color(black, "0.25"))
	var quote cart
	if err := json.Unmarshal(preview(item, 200).Data, &quote); err != nil {
		t.Fatal(err)
	}
	if quote.Total != "60000" || len(quote.Lines) != 1 || quote.Lines[0].Quantity != "0.75" || quote.Lines[0].Subtotal != "60000" {
		t.Fatal(quote)
	}
	key := stockKey()
	payload := fields{"items": []fields{item}, "method": "CASH", "expected_total_idr": "60000"}
	unreviewed := color(white, "0.5")
	delete(unreviewed, "expected_stock_unit")
	cash.call(t, "POST", "sales", fields{"items": []fields{thread("kg", "80000", unreviewed)}, "method": "CASH", "expected_total_idr": "40000"}, stockKey(), 422)
	assertState(0, 0, "1000", "1000", "10")
	saved, _ := cash.call(t, "POST", "sales", payload, key, 201)
	assertState(1, 2, "500", "750", "10")
	again, h := cash.call(t, "POST", "sales", payload, key, 201)
	if h.Get("Idempotency-Replayed") != "true" || !reflect.DeepEqual(saved.object(t), again.object(t)) {
		t.Fatal("incorrect replay")
	}
	assertState(1, 2, "500", "750", "10")

	reg := fields{"kind": "REGULAR", "product_id": regular, "sale_unit_id": unit, "quantity": "2", "expected_stock_unit": "pcs", "expected_stock_factor": "1", "expected_unit_price_idr": "1000"}
	expensiveBlack := color(black, "1")
	mixed := []fields{reg, thread("kg", "80000", color(white, "0.1")), thread("kg", "90000", expensiveBlack, color(white, "0.05"))}
	order := fields{"items": mixed, "method": "CASH", "expected_total_idr": "104500"}
	reject, _ := cash.call(t, "POST", "sales", order, stockKey(), 409)
	if reject.Code != "INSUFFICIENT_STOCK" {
		t.Fatal(reject)
	}
	assertState(1, 2, "500", "750", "10")
	expensiveBlack["weight"] = "0.2"
	order["expected_total_idr"] = "32500"
	mixedSale, _ := cash.call(t, "POST", "sales", order, stockKey(), 201)
	assertState(2, 5, "350", "550", "8")
	detail := func(sale inventoryResponse) []saleLine {
		t.Helper()
		r, _ := cash.call(t, "GET", "sales/"+sale.object(t)["id"].(string), nil, "", 200)
		var data cart
		if err := json.Unmarshal(r.Data, &data); err != nil {
			t.Fatal(err)
		}
		return data.Lines
	}
	if lines := detail(mixedSale); len(lines) != 3 || lines[0].Kind != "REGULAR" || lines[1].Price != "80000" || lines[2].Price != "90000" {
		t.Fatal(lines)
	}
	owner.call(t, "PATCH", path, fields{"name": "Nama baru"}, "", 200)
	owner.call(t, "PATCH", path+"/stock-items/"+white, fields{"color_name": "Warna baru"}, "", 200)
	if lines := detail(saved); !reflect.DeepEqual(lines, quote.Lines) {
		t.Fatalf("historical detail differs from original quote: %+v", lines)
	}
	stocks := quote.Lines[0].Stock
	if len(stocks) != 2 || *stocks[0].Color != "Putih" || stocks[0].Quantity != "0.5" || stocks[0].Required != "500" ||
		*stocks[1].Color != "Hitam" || stocks[1].Quantity != "0.25" || stocks[1].Required != "250" || stocks[0].Factor != "1000" || stocks[1].Factor != "1000" {
		t.Fatal(stocks)
	}
}
