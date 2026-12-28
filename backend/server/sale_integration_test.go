package server

import (
	"crypto/rand"
	"os"
	"reflect"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"toko-berkah-pos/backend/internal/accounts"
)

// Use a disposable, empty database migrated through 003.
func TestRegularCash(t *testing.T) {
	dsn := os.Getenv("POS_SALE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set POS_SALE_TEST_DATABASE_URL to an empty migrated database")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid database URL")
	}
	defer pool.Close()
	var correctRole bool
	if err := pool.QueryRow(ctx, `SELECT current_user='pos_runtime' AND current_setting('server_version_num')::int/10000=17
		AND NOT has_schema_privilege(current_user,'pos','CREATE')`).Scan(&correctRole); err != nil || !correctRole {
		t.Fatal("requires non-owner pos_runtime on PG17", err)
	}
	password := rand.Text()
	if err := accounts.Bootstrap(ctx, pool, accounts.Input{Username: "owner", DisplayName: "Pemilik", Password: password}); err != nil {
		t.Fatal(err)
	}
	handler := routes(pool, config{origin: "https://pos.test", timezone: "Asia/Jakarta"})
	manager := inventoryClient{handler: handler}
	manager.login(t, "owner", password)
	newCashier := func(name string) inventoryClient {
		manager.call(t, "POST", "users", fields{"username": name, "display_name": name, "role": "CASHIER", "password": password}, "", 201)
		c := inventoryClient{handler: handler}
		c.login(t, name, password)
		return c
	}
	cash, other := newCashier("cash"), newCashier("other")
	create := func(path string, body fields) string {
		t.Helper()
		r, _ := manager.call(t, "POST", path, body, "", 201)
		return r.object(t)["id"].(string)
	}
	product := create("products", fields{"name": "Jarum", "kind": "REGULAR"})
	path := "products/" + product
	stock := create(path+"/stock-items", fields{"base_unit": "pcs"})
	unit := create(path+"/sale-units", fields{"label": "lusin", "price_idr": "12000", "stock_factor": "12"})
	manager.call(t, "PATCH", path, fields{"is_active": true}, "", 200)
	manager.call(t, "POST", "stock-items/"+stock+"/opening", fields{"quantity": "100"}, stockKey(), 200)
	// Each product has exactly one sale method, so units with different factors
	// are configured on separate products.
	pcsProduct := create("products", fields{"name": "Pcs Uji", "kind": "REGULAR"})
	pcsPath := "products/" + pcsProduct
	pcsStock := create(pcsPath+"/stock-items", fields{"base_unit": "pcs"})
	pcs := create(pcsPath+"/sale-units", fields{"label": "pcs", "price_idr": "1000", "stock_factor": "1"})
	manager.call(t, "PATCH", pcsPath, fields{"is_active": true}, "", 200)
	manager.call(t, "POST", "stock-items/"+pcsStock+"/opening", fields{"quantity": "76"}, stockKey(), 200)
	microProduct := create("products", fields{"name": "Mikro Uji", "kind": "REGULAR"})
	microPath := "products/" + microProduct
	microStock := create(microPath+"/stock-items", fields{"base_unit": "pcs"})
	micro := create(microPath+"/sale-units", fields{"label": "mikro", "price_idr": "1000000", "stock_factor": "0.000001"})
	manager.call(t, "PATCH", microPath, fields{"is_active": true}, "", 200)
	manager.call(t, "POST", "stock-items/"+microStock+"/opening", fields{"quantity": "1"}, stockKey(), 200)
	// Round each half rupiah before summing. Preview must not reserve stock.
	fraction := fields{"kind": "REGULAR", "product_id": pcsProduct, "sale_unit_id": pcs, "quantity": "0.0005"}
	rounded, _ := cash.call(t, "POST", "sales/preview", fields{"items": []fields{fraction, fraction}}, "", 200)
	if rounded.object(t)["total_idr"] != "2" {
		t.Fatal("half-up must be applied per line")
	}
	fraction["quantity"] = "0.0001"
	cash.call(t, "POST", "sales/preview", fields{"items": []fields{fraction}}, "", 422)
	fraction["quantity"] = "1000000000000"
	cash.call(t, "POST", "sales/preview", fields{"items": []fields{fraction}}, "", 422)
	fraction["quantity"] = "0.0000001"
	cash.call(t, "POST", "sales/preview", fields{"items": []fields{fraction}}, "", 422)
	fraction["product_id"], fraction["sale_unit_id"], fraction["quantity"] = microProduct, micro, "0.000001"
	cash.call(t, "POST", "sales/preview", fields{"items": []fields{fraction}}, "", 422)
	line := fields{"kind": "REGULAR", "product_id": product, "sale_unit_id": unit, "quantity": "2"}
	preview, _ := cash.call(t, "POST", "sales/preview", fields{"items": []fields{line}}, "", 200)
	c := preview.object(t)
	if c["total_idr"] != "24000" || c["stock_requirements"].([]any)[0].(map[string]any)["required"] != "24" {
		t.Fatal(c)
	}
	line["expected_stock_factor"] = "12"
	line["expected_unit_price_idr"] = "12000"
	line["expected_stock_unit"] = "pcs"
	payload := fields{"method": "CASH", "items": []fields{line}, "expected_total_idr": "24000"}
	cash.call(t, "POST", "sales", fields{"method": "CARD", "items": []fields{line}, "expected_total_idr": "24000"}, stockKey(), 422)
	manager.call(t, "POST", "sales", payload, stockKey(), 403)
	checkState := func(stockID, q string, sales, lines, moves int) {
		t.Helper()
		var qty string
		var s, l, m, claims int
		err := pool.QueryRow(ctx, `SELECT quantity::text,(SELECT count(*) FROM pos.sales),(SELECT count(*) FROM pos.sale_items),
			(SELECT count(*) FROM pos.stock_movements m JOIN pos.stock_events e ON m.event_id=e.id WHERE e.kind='SALE'),
			(SELECT count(*) FROM pos.idempotency_records WHERE operation='SALE_CREATE') FROM pos.stock_balances WHERE stock_item_id=$1`, stockID).Scan(&qty, &s, &l, &m, &claims)
		if err != nil || qty != q || s != sales || l != lines || m != moves || claims != sales {
			t.Fatalf("state qty=%s sales=%d lines=%d debits=%d claims=%d err=%v", qty, s, l, m, claims, err)
		}
	}
	key := stockKey()
	saved, h := cash.call(t, "POST", "sales", payload, key, 201)
	result := saved.object(t)
	salePath := "sales/" + result["id"].(string)
	if h.Get("Location") != "/api/v1/"+salePath || result["status"] != "SUCCESS" || result["total_idr"] != "24000" {
		t.Fatal(result)
	}
	checkState(stock, "76", 1, 1, 1)
	movement, _ := manager.call(t, "GET", "stock-items/"+stock+"/movements?kind=SALE", nil, "", 200)
	if m := movement.list(t); len(m) != 1 || m[0]["delta"] != "-24" || m[0]["sale_number"] != result["sale_number"] {
		t.Fatal(m)
	}
	replayed, h := cash.call(t, "POST", "sales", payload, key, 201)
	if h.Get("Idempotency-Replayed") != "true" || h.Get("Location") != "/api/v1/"+salePath || !reflect.DeepEqual(replayed.object(t), result) {
		t.Fatal("incorrect replay")
	}
	checkState(stock, "76", 1, 1, 1)
	recovery := "sales/operation-results/" + key + "?operation=SALE_CREATE"
	found, h := cash.call(t, "GET", recovery, nil, "", 200)
	if h.Get("Cache-Control") != "no-store" || !reflect.DeepEqual(found.object(t)["result"], map[string]any(result)) {
		t.Fatal("incorrect recovery")
	}
	foreign, _ := other.call(t, "GET", recovery, nil, "", 404)
	if foreign.Code != "OPERATION_RESULT_NOT_FOUND" {
		t.Fatal(foreign.Code)
	}
	manager.call(t, "GET", recovery, nil, "", 403)
	payload["expected_total_idr"] = "12000"
	reject, _ := cash.call(t, "POST", "sales", payload, key, 409)
	if reject.Code != "IDEMPOTENCY_CONFLICT" {
		t.Fatal(reject)
	}
	reject, _ = cash.call(t, "POST", "sales", payload, stockKey(), 409)
	if reject.Code != "TOTAL_CHANGED" {
		t.Fatal(reject)
	}
	payload["expected_total_idr"] = "24000"
	manager.call(t, "PATCH", path+"/sale-units/"+unit, fields{"price_idr": "13000"}, "", 200)
	reject, _ = cash.call(t, "POST", "sales", payload, stockKey(), 409)
	if reject.Code != "PRICE_CHANGED" || reject.Context["current_unit_price_idr"] != "13000" {
		t.Fatal(reject)
	}
	manager.call(t, "PATCH", path+"/sale-units/"+unit, fields{"stock_factor": "10"}, "", 200)
	reject, _ = cash.call(t, "POST", "sales", payload, stockKey(), 409)
	if reject.Code != "STOCK_FACTOR_CHANGED" || reject.Context["current_stock_quantity"] != "20" {
		t.Fatal(reject)
	}
	checkState(stock, "76", 1, 1, 1)
	detail, _ := manager.call(t, "GET", salePath, nil, "", 200)
	detailObject := detail.object(t)
	if detailObject["created_by_name"] != "cash" {
		t.Fatal(detailObject["created_by_name"])
	}
	snapshot := detailObject["items"].([]any)[0].(map[string]any)
	if snapshot["unit_price_idr"] != "12000" || snapshot["stock_lines"].([]any)[0].(map[string]any)["stock_factor"] != "12" {
		t.Fatal(snapshot)
	}
	history, _ := other.call(t, "GET", "sales?method=CASH&status=SUCCESS&sale_number="+result["sale_number"].(string), nil, "", 200)
	if v := history.list(t); len(v) != 1 || v[0]["id"] != result["id"] || !reflect.DeepEqual(v[0]["item_names"], []any{"Jarum"}) || v[0]["sender_name"] != nil {
		t.Fatal(v)
	}
	if v := history.list(t); len(v) != 1 {
		t.Fatal(v)
	} else if _, ok := v[0]["sender_name"]; !ok {
		t.Fatal("sale summary must include sender_name", v)
	}

	line["quantity"] = "4"
	line["expected_unit_price_idr"] = "13000"
	line["expected_stock_factor"] = "10"
	payload["items"] = []fields{line, line}
	payload["expected_total_idr"] = "104000"
	reject, _ = cash.call(t, "POST", "sales", payload, stockKey(), 409)
	if reject.Code != "INSUFFICIENT_STOCK" || reject.Context["shortages"].([]any)[0].(map[string]any)["required"] != "80" {
		t.Fatal(reject)
	}
	checkState(stock, "76", 1, 1, 1)
	// Two rows consume the last 76 pcs together, with one aggregated movement.
	pcsLine := fields{"kind": "REGULAR", "product_id": pcsProduct, "sale_unit_id": pcs, "quantity": "38",
		"expected_stock_factor": "1", "expected_unit_price_idr": "1000", "expected_stock_unit": "pcs"}
	pcsPayload := fields{"method": "CASH", "items": []fields{pcsLine, pcsLine}, "expected_total_idr": "76000"}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var responses [2]inventoryResponse
	for i := range responses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			responses[i], _ = cash.call(t, "POST", "sales", pcsPayload, stockKey(), 0)
		}()
	}
	close(start)
	wg.Wait()
	wins := 0
	for _, r := range responses {
		switch r.httpStatus {
		case 201:
			wins++
		case 409:
			if r.Code != "INSUFFICIENT_STOCK" {
				t.Fatal(r.Code)
			}
		default:
			t.Fatal(r.httpStatus, r.Code)
		}
	}
	if wins != 1 {
		t.Fatal("expected exactly one completed sale")
	}
	checkState(pcsStock, "0", 2, 3, 2)
	var revision string
	if err := pool.QueryRow(ctx, `SELECT revision::text FROM pos.stock_balances WHERE stock_item_id=$1`, stock).Scan(&revision); err != nil {
		t.Fatal(err)
	}
	manager.call(t, "POST", "stock-items/"+stock+"/adjustments", fields{"counted_quantity": "0", "reason": "uji arsip", "expected_stock_revision": revision}, stockKey(), 200)
	archived, _ := manager.call(t, "DELETE", path, nil, "", 200)
	if archived.object(t)["archived"] != true {
		t.Fatal("product with sales must be archived", archived.object(t))
	}
	oldSale, _ := manager.call(t, "GET", salePath, nil, "", 200)
	if items := oldSale.object(t)["items"].([]any); len(items) != 1 || items[0].(map[string]any)["product_name"] != "Jarum" {
		t.Fatal("sale history must stay readable after archive", oldSale.object(t))
	}
	if catalog, _ := cash.call(t, "GET", "products?q=Jarum", nil, "", 200); len(catalog.list(t)) != 0 {
		t.Fatal("archived product must be hidden from cashier catalog")
	}
	if created := create("products", fields{"name": "Jarum", "kind": "REGULAR"}); created == product {
		t.Fatal("reused name must create a new product")
	}
}
