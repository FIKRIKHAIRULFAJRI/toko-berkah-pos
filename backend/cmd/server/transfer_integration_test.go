package main

import (
	"crypto/rand"
	"os"
	"reflect"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"toko-berkah-pos/backend/internal/accounts"
)

func TestTransferLifecycle(t *testing.T) {
	dsn := os.Getenv("POS_TRANSFER_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires a freshly migrated disposable PostgreSQL database")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid database configuration")
	}
	defer pool.Close()
	var runtime bool
	err = pool.QueryRow(ctx, `SELECT current_user='pos_runtime' AND current_setting('server_version_num')::int/10000=17 AND NOT has_schema_privilege(current_user,'pos','CREATE')`).Scan(&runtime)
	if err != nil || !runtime {
		t.Fatal("requires non-owner pos_runtime on PG17", err)
	}
	pw := rand.Text()
	if err := accounts.Bootstrap(ctx, pool, accounts.Input{Username: "owner", DisplayName: "Owner", Password: pw}); err != nil {
		t.Fatal(err)
	}
	handler := routes(pool, config{origin: "https://pos.test", timezone: "Asia/Jakarta"})
	manager, cash, other := inventoryClient{handler: handler}, inventoryClient{handler: handler}, inventoryClient{handler: handler}
	manager.login(t, "owner", pw)
	for _, name := range []string{"cash", "other"} {
		manager.call(t, "POST", "users", fields{"username": name, "role": "CASHIER", "display_name": name, "password": pw}, "", 201)
	}
	cash.login(t, "cash", pw)
	other.login(t, "other", pw)
	create := func(path string, body fields) string {
		t.Helper()
		resp, _ := manager.call(t, "POST", path, body, "", 201)
		return resp.object(t)["id"].(string)
	}
	regular := create("products", fields{"kind": "REGULAR", "name": "Jarum"})
	thread := create("products", fields{"kind": "THREAD", "name": "Benang"})
	needle := create("products/"+regular+"/stock-items", fields{"base_unit": "pcs"})
	unit := create("products/"+regular+"/sale-units", fields{"label": "pak", "stock_factor": "2", "price_idr": "100"})
	white := create("products/"+thread+"/stock-items", fields{"base_unit": "g", "color_name": "Putih"})
	black := create("products/"+thread+"/stock-items", fields{"base_unit": "g", "color_name": "Hitam"})
	for _, id := range []string{regular, thread} {
		manager.call(t, "PATCH", "products/"+id, fields{"is_active": true}, "", 200)
	}
	for _, id := range []string{needle, white, black} {
		manager.call(t, "POST", "stock-items/"+id+"/opening", fields{"quantity": "100"}, stockKey(), 200)
	}
	state := func(q1, q2, q3 string, sales, reversals, moves int) {
		t.Helper()
		var d, v, m int
		err := pool.QueryRow(ctx, `SELECT count(*) FILTER(WHERE kind='SALE'),count(*) FILTER(WHERE kind='SALE_REVERSAL'),
			(SELECT count(*) FROM pos.stock_movements sm JOIN pos.stock_events se ON sm.event_id=se.id WHERE se.sale_id IS NOT NULL) FROM pos.stock_events`).Scan(&d, &v, &m)
		if err != nil || d != sales || v != reversals || m != moves {
			t.Fatalf("sale events=%d reversal events=%d movements=%d err=%v", d, v, m, err)
		}
		for id, want := range map[string]string{needle: q1, white: q2, black: q3} {
			var q string
			if err := pool.QueryRow(ctx, `SELECT quantity::text FROM pos.stock_balances WHERE stock_item_id=$1`, id).Scan(&q); err != nil || q != want {
				t.Fatalf("balance %s: got %s want %s err=%v", id, q, want, err)
			}
		}
	}
	makeTransfer := func(items []fields, total string) (string, string) {
		t.Helper()
		key := stockKey()
		resp, _ := cash.call(t, "POST", "sales", fields{"method": "TRANSFER", "items": items, "expected_total_idr": total}, key, 201)
		s := resp.object(t)
		if s["status"] != "PENDING_CONFIRMATION" || s["revision"] != float64(1) {
			t.Fatal(s)
		}
		return "sales/" + s["id"].(string), key
	}
	detail := func(path string) fields {
		r, _ := cash.call(t, "GET", path, nil, "", 200)
		return r.object(t)
	}
	recover := func(client *inventoryClient, key, op, status string) {
		t.Helper()
		r, _ := client.call(t, "GET", "sales/operation-results/"+key+"?operation="+op, nil, "", 200)
		if r.object(t)["result"].(map[string]any)["status"] != status {
			t.Fatal("incorrect replay snapshot", op)
		}
	}
	reg := fields{"kind": "REGULAR", "product_id": regular, "sale_unit_id": unit, "quantity": "1", "expected_unit_price_idr": "100", "expected_stock_factor": "2", "expected_stock_unit": "pcs"}
	colors := []fields{{"stock_item_id": white, "weight": "20", "expected_stock_unit": "g"}, {"stock_item_id": black, "weight": "30", "expected_stock_unit": "g"}}
	yarn := fields{"kind": "THREAD", "product_id": thread, "unit_label": "g", "unit_price_idr": "10", "colors": colors}
	path, createKey := makeTransfer([]fields{reg, yarn}, "600")
	state("100", "100", "100", 0, 0, 0)
	s := detail(path)
	if s["confirmed_at"] != nil || s["payment"].(map[string]any)["confirmed_by"] != nil {
		t.Fatal("pending confirmation data")
	}
	lineID := s["items"].([]any)[0].(map[string]any)["id"]
	manager.call(t, "PATCH", "products/"+regular+"/sale-units/"+unit, fields{"price_idr": "150", "stock_factor": "3"}, "", 200)
	reg["quantity"] = "2"
	reg["existing_line_id"] = lineID
	fresh := fields{"kind": "REGULAR", "product_id": regular, "sale_unit_id": unit, "quantity": "1", "expected_unit_price_idr": "150", "expected_stock_factor": "3", "expected_stock_unit": "pcs"}
	items := []fields{reg, fresh, yarn}
	cash.call(t, "POST", "sales/preview", fields{"sale_id": s["id"], "revision": 1, "items": items}, "", 200)
	update := fields{"revision": 1, "items": items, "expected_total_idr": "850"}
	updateKey := stockKey()
	cash.call(t, "PUT", path+"/items", fields{"revision": 1, "items": []fields{reg, reg}, "expected_total_idr": "400"}, stockKey(), 422)
	noToken := cash
	noToken.csrf = ""
	noToken.call(t, "PUT", path+"/items", update, updateKey, 403)
	updated, _ := cash.call(t, "PUT", path+"/items", update, updateKey, 200)
	if updated.object(t)["revision"] != float64(2) {
		t.Fatal("revision not advanced")
	}
	confirm := fields{"revision": 1, "sender_name": "Rina", "bank_reference": " 000A "}
	errResp, _ := cash.call(t, "POST", path+"/confirm-transfer", confirm, stockKey(), 409)
	if errResp.Code != "REVISION_CONFLICT" {
		t.Fatal(errResp.Code)
	}
	state("100", "100", "100", 0, 0, 0)
	confirm["revision"] = 2
	manager.call(t, "PATCH", "products/"+regular+"/sale-units/"+unit, fields{"price_idr": "999", "stock_factor": "4"}, "", 200)
	cash.call(t, "POST", path+"/confirm-transfer", fields{"revision": 2, "bank_reference": "000A"}, stockKey(), 422)
	confirmKey := stockKey()
	cash.call(t, "POST", path+"/confirm-transfer", confirm, confirmKey, 200)
	original := detail(path)
	payment := original["payment"].(map[string]any)
	if payment["bank_reference"] != "000A" || payment["sender_name"] != "Rina" || original["total_idr"] != "850" {
		t.Fatal(original)
	}
	state("93", "80", "70", 1, 0, 3)
	manager.call(t, "PATCH", "products/"+regular+"/sale-units/"+unit, fields{"price_idr": "150", "stock_factor": "3"}, "", 200)
	for _, op := range []struct {
		method, path, key string
		body              fields
	}{{"PUT", path + "/items", updateKey, update}, {"POST", path + "/confirm-transfer", confirmKey, confirm}} {
		_, h := cash.call(t, op.method, op.path, op.body, op.key, 200)
		if h.Get("Idempotency-Replayed") != "true" {
			t.Fatal("expected replay")
		}
	}
	recover(&cash, createKey, "SALE_CREATE", "PENDING_CONFIRMATION")
	recover(&cash, updateKey, "SALE_UPDATE_ITEMS", "PENDING_CONFIRMATION")
	recover(&cash, confirmKey, "SALE_CONFIRM_TRANSFER", "SUCCESS")
	other.call(t, "GET", "sales/operation-results/"+confirmKey+"?operation=SALE_CONFIRM_TRANSFER", nil, "", 404)

	cancel := fields{"revision": 3, "reason": "Barang kembali sebagian", "returned_stock": []fields{{"stock_item_id": black, "quantity": "31"}}}
	cash.call(t, "POST", path+"/cancel-success", cancel, stockKey(), 403)
	manager.call(t, "POST", path+"/cancel-success", cancel, stockKey(), 422)
	state("93", "80", "70", 1, 0, 3)
	cancel["returned_stock"] = []fields{{"stock_item_id": black, "quantity": "10"}}
	cancelKey := stockKey()
	manager.call(t, "POST", path+"/cancel-success", cancel, cancelKey, 200)
	_, h := manager.call(t, "POST", path+"/cancel-success", cancel, cancelKey, 200)
	if h.Get("Idempotency-Replayed") != "true" {
		t.Fatal("reversal not replayed")
	}
	recover(&manager, cancelKey, "SALE_CANCEL_SUCCESS", "CANCELLED")
	cash.call(t, "GET", "sales/operation-results/"+cancelKey+"?operation=SALE_CANCEL_SUCCESS", nil, "", 403)
	final := detail(path)
	if final["cancelled_at"] == nil || !reflect.DeepEqual(original["items"], final["items"]) || !reflect.DeepEqual(original["payment"], final["payment"]) {
		t.Fatal("lost original confirmation or items")
	}
	returns := final["cancellation"].(map[string]any)["returned_stock"].([]any)
	if len(returns) != 1 || returns[0].(map[string]any)["base_unit"] != "g" || returns[0].(map[string]any)["quantity"] != "10" {
		t.Fatal(returns)
	}
	state("93", "80", "80", 1, 1, 4)

	colors[1]["weight"] = "81"
	pending, _ := makeTransfer([]fields{fresh, yarn}, "1160")
	confirm = fields{"revision": 1, "sender_name": "Rina", "bank_reference": "000B"}
	errResp, _ = cash.call(t, "POST", pending+"/confirm-transfer", confirm, stockKey(), 409)
	if errResp.Code != "INSUFFICIENT_STOCK" || detail(pending)["status"] != "PENDING_CONFIRMATION" {
		t.Fatal(errResp)
	}
	state("93", "80", "80", 1, 1, 4)
	pendingKey := stockKey()
	cash.call(t, "PUT", pending+"/items", fields{"revision": 1, "items": []fields{fresh}, "expected_total_idr": "150"}, stockKey(), 200)
	cash.call(t, "POST", pending+"/cancel-pending-transfer", fields{"revision": 2}, pendingKey, 200)
	cash.call(t, "POST", pending+"/cancel-pending-transfer", fields{"revision": 2}, pendingKey, 200)
	recover(&cash, pendingKey, "SALE_CANCEL_PENDING_TRANSFER", "CANCELLED")
	if p := detail(pending)["payment"].(map[string]any); p["bank_reference"] != nil || p["confirmed_by"] != nil {
		t.Fatal(p)
	}
	state("93", "80", "80", 1, 1, 4)

	paths := [2]string{}
	for i := range paths {
		paths[i], _ = makeTransfer([]fields{fresh}, "150")
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var results [2]inventoryResponse
	for i := range paths {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i], _ = cash.call(t, "POST", paths[i]+"/confirm-transfer", confirm, stockKey(), 0)
		}()
	}
	close(start)
	wg.Wait()
	win, lose := "", ""
	for i, r := range results {
		switch {
		case r.httpStatus == 200:
			win = paths[i]
		case r.httpStatus == 409 && r.Code == "BANK_REFERENCE_ALREADY_USED":
			lose = paths[i]
		default:
			t.Fatal(r.httpStatus, r.Code)
		}
	}
	if win == "" || lose == "" {
		t.Fatal("expected one committed reference")
	}
	manager.call(t, "POST", win+"/cancel-success", fields{"revision": 2, "reason": "Tidak ada barang kembali", "returned_stock": []fields{}}, stockKey(), 200)
	errResp, _ = cash.call(t, "POST", lose+"/confirm-transfer", confirm, stockKey(), 409)
	if errResp.Code != "BANK_REFERENCE_ALREADY_USED" || detail(lose)["status"] != "PENDING_CONFIRMATION" {
		t.Fatal(errResp)
	}
	state("90", "80", "80", 2, 2, 5)
	paid, _ := cash.call(t, "POST", "sales", fields{"method": "CASH", "expected_total_idr": "150", "items": []fields{fresh}}, stockKey(), 201)
	cashPath := "sales/" + paid.object(t)["id"].(string)
	manager.call(t, "POST", cashPath+"/cancel-success", fields{"revision": 1, "reason": "Kembali utuh", "returned_stock": []fields{{"stock_item_id": needle, "quantity": "3"}}}, stockKey(), 200)
	state("90", "80", "80", 3, 3, 7)
}
