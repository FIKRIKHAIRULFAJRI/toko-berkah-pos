package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"toko-berkah-pos/backend/internal/accounts"
)

type inventoryClient struct {
	handler http.Handler
	cookie  *http.Cookie
	csrf    string
}
type inventoryResponse struct {
	Data       json.RawMessage
	Code       string
	Context    fields
	httpStatus int
	Pagination struct {
		Next string `json:"next_cursor"`
	}
}

func (c *inventoryClient) call(t *testing.T, method, path string, body any, key string, want int) (inventoryResponse, http.Header) {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, "https://pos.test/api/v1/"+path, bytes.NewReader(b))
	req.Header.Set("Origin", "https://pos.test")
	req.Header.Set("X-CSRF-Token", c.csrf)
	req.Header.Set("Idempotency-Key", key)
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, req)
	var result inventoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	result.httpStatus = w.Code
	if want != 0 && w.Code != want {
		t.Fatalf("%s %s: HTTP %d %s, want %d", method, path, w.Code, result.Code, want)
	}
	if cookies := w.Result().Cookies(); len(cookies) > 0 {
		c.cookie = cookies[0]
		var session struct {
			CSRF string `json:"csrf_token"`
		}
		if err := json.Unmarshal(result.Data, &session); err != nil {
			t.Fatal(err)
		}
		c.csrf = session.CSRF
	}
	return result, w.Header()
}
func (c *inventoryClient) login(t *testing.T, name, password string) {
	t.Helper()
	c.call(t, "GET", "auth/session", nil, "", 200)
	c.call(t, "POST", "auth/login", fields{"username": name, "password": password}, "", 200)
}
func (r inventoryResponse) object(t *testing.T) fields {
	t.Helper()
	var data fields
	if err := json.Unmarshal(r.Data, &data); err != nil {
		t.Fatal(err)
	}
	return data
}
func (r inventoryResponse) list(t *testing.T) []fields {
	t.Helper()
	var data []fields
	if err := json.Unmarshal(r.Data, &data); err != nil {
		t.Fatal(err)
	}
	return data
}
func stockKey() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Requires a separate, freshly migrated, disposable PostgreSQL 17 database.
func TestInventoryLifecycle(t *testing.T) {
	dsn := os.Getenv("POS_INVENTORY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set POS_INVENTORY_TEST_DATABASE_URL to an empty migrated database")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid database URL")
	}
	defer pool.Close()
	var nonOwner bool
	err = pool.QueryRow(ctx, `SELECT current_setting('server_version_num')::int/10000=17 AND current_user='pos_runtime'
		AND NOT has_schema_privilege(current_user,'pos','CREATE')`).Scan(&nonOwner)
	if err != nil || !nonOwner {
		t.Fatal("requires PostgreSQL 17 and non-owner pos_runtime", err)
	}
	password := rand.Text()
	if err := accounts.Bootstrap(ctx, pool, accounts.Input{Username: "owner", DisplayName: "Pengelola", Password: password}); err != nil {
		t.Fatal(err)
	}
	handler := routes(pool, config{origin: "https://pos.test", timezone: "Asia/Jakarta"})
	manager := inventoryClient{handler: handler}
	manager.login(t, "owner", password)
	manager.call(t, "POST", "users", fields{"username": "cash", "password": password, "display_name": "Kasir", "role": "CASHIER"}, "", 201)
	cash := inventoryClient{handler: handler}
	cash.login(t, "cash", password)

	save := func(method, path string, f fields, status int) fields {
		t.Helper()
		r, _ := manager.call(t, method, path, f, "", status)
		return r.object(t)
	}
	jarum := "products/" + save("POST", "products", fields{"kind": "REGULAR", "name": "Jarum"}, 201)["id"].(string)
	manager.call(t, "PATCH", jarum, fields{"is_active": true}, "", 409)
	cash.call(t, "GET", jarum, nil, "", 404)
	stockID := save("POST", jarum+"/stock-items", fields{"base_unit": "pcs"}, 201)["id"].(string)
	stock := "stock-items/" + stockID
	manager.call(t, "POST", jarum+"/sale-units", fields{"label": " PCS ", "price_idr": "12000", "stock_factor": "12"}, "", 409)
	unit := save("POST", jarum+"/sale-units", fields{"label": "lusin", "price_idr": "12000", "stock_factor": "12"}, 201)
	save("PATCH", jarum, fields{"is_active": true}, 200)
	manager.call(t, "PATCH", jarum+"/sale-units/"+unit["id"].(string), fields{"is_active": false}, "", 409)
	detail, _ := cash.call(t, "GET", jarum, nil, "", 200)
	units := detail.object(t)["sale_units"].([]any)
	if len(units) != 1 || units[0].(map[string]any)["stock_factor"] != "12" {
		t.Fatal("expected lusin factor 12")
	}
	found, _ := cash.call(t, "GET", "products?q=jar&kind=REGULAR", nil, "", 200)
	if list := found.list(t); len(list) != 1 || list[0]["name"] != "Jarum" {
		t.Fatal("cashier catalog search")
	}
	cash.call(t, "PATCH", jarum, fields{"name": "X"}, "", 403)
	cash.call(t, "POST", stock+"/receipts", fields{"quantity": "1"}, stockKey(), 403)
	cash.call(t, "GET", stock, nil, "", 403)
	noCSRF := manager
	noCSRF.csrf = ""
	noCSRF.call(t, "PATCH", jarum, fields{"name": "X"}, "", 403)

	open, _ := manager.call(t, "POST", stock+"/opening", fields{"quantity": "0"}, stockKey(), 200)
	first := open.object(t)
	if first["event_id"] != nil || first["opening_set"] != true || first["stock_revision"] != "1" {
		t.Fatal(first)
	}
	rejected, _ := manager.call(t, "POST", stock+"/opening", fields{"quantity": "1"}, stockKey(), 409)
	if rejected.Code != "OPENING_ALREADY_SET" {
		t.Fatal(rejected.Code)
	}
	history, _ := manager.call(t, "GET", stock+"/movements", nil, "", 200)
	if len(history.list(t)) != 0 {
		t.Fatal("opening zero wrote movement")
	}
	// A zero opening advances revision but creates no historical unit snapshot.
	save("PATCH", jarum+"/stock-items/"+stockID, fields{"base_unit": "buah"}, 200)
	save("PATCH", jarum+"/stock-items/"+stockID, fields{"base_unit": "pcs"}, 200)

	key := stockKey()
	var wg sync.WaitGroup
	var results [2]inventoryResponse
	var headers [2]http.Header
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], headers[i] = manager.call(t, "POST", stock+"/receipts", fields{"quantity": "100"}, key, 201)
		}()
	}
	wg.Wait()
	if !reflect.DeepEqual(results[0].object(t), results[1].object(t)) || headers[0].Get("Idempotency-Replayed") == headers[1].Get("Idempotency-Replayed") {
		t.Fatal("concurrent replay mismatch")
	}
	history, _ = manager.call(t, "GET", stock+"/movements", nil, "", 200)
	if moves := history.list(t); len(moves) != 1 || moves[0]["delta"] != "100" {
		t.Fatal(moves)
	}
	old := save("GET", stock, nil, 200)
	if old["quantity"] != "100" || old["stock_revision"] != "2" {
		t.Fatal(old)
	}
	manager.call(t, "POST", stock+"/receipts", fields{"quantity": "101"}, key, 409)
	manager.call(t, "POST", stock+"/receipts", fields{"quantity": "5"}, stockKey(), 201)
	conflict, _ := manager.call(t, "POST", stock+"/adjustments", fields{"counted_quantity": "100", "reason": "hitung", "expected_stock_revision": old["stock_revision"]}, stockKey(), 409)
	if conflict.Code != "STOCK_REVISION_CONFLICT" || conflict.Context["current_quantity"] != "105" || conflict.Context["current_stock_revision"] != "3" {
		t.Fatal(conflict)
	}
	current := save("GET", stock, nil, 200)
	if current["quantity"] != "105" || current["stock_revision"] != "3" {
		t.Fatal(current)
	}
	replayed, h := manager.call(t, "POST", stock+"/receipts", fields{"quantity": "100"}, key, 201)
	if h.Get("Idempotency-Replayed") != "true" || replayed.object(t)["quantity"] != "100" {
		t.Fatal("replay returned current balance instead of original result")
	}
	noop, _ := manager.call(t, "POST", stock+"/adjustments", fields{"counted_quantity": "105", "reason": "cocok", "expected_stock_revision": "3"}, stockKey(), 200)
	if v := noop.object(t); v["changed"] != false || v["event_id"] != nil || v["stock_revision"] != "3" {
		t.Fatal(v)
	}
	manager.call(t, "PATCH", jarum+"/stock-items/"+stockID, fields{"base_unit": "kg"}, "", 409)

	thread := "products/" + save("POST", "products", fields{"kind": "THREAD", "name": "Benang"}, 201)["id"].(string)
	red := "stock-items/" + save("POST", thread+"/stock-items", fields{"color_name": "Merah", "base_unit": "kg"}, 201)["id"].(string)
	blue := "stock-items/" + save("POST", thread+"/stock-items", fields{"color_name": "Biru", "base_unit": "kg"}, 201)["id"].(string)
	save("PATCH", thread, fields{"is_active": true}, 200)
	manager.call(t, "POST", red+"/opening", fields{"quantity": "0.1234560"}, stockKey(), 200)
	manager.call(t, "POST", blue+"/receipts", fields{"quantity": "2"}, stockKey(), 201)
	manager.call(t, "POST", blue+"/opening", fields{"quantity": "0"}, stockKey(), 409)
	manager.call(t, "POST", blue+"/receipts", fields{"quantity": "0.0000001"}, stockKey(), 422)
	manager.call(t, "POST", blue+"/receipts", fields{"quantity": "999999999999"}, stockKey(), 422)
	if save("GET", red, nil, 200)["quantity"] != "0.123456" || save("GET", blue, nil, 200)["quantity"] != "2" {
		t.Fatal("color balances")
	}
	manager.call(t, "POST", blue+"/adjustments", fields{"counted_quantity": "1.75", "reason": "hitung fisik", "expected_stock_revision": "1"}, stockKey(), 200)
	history, _ = manager.call(t, "GET", blue+"/movements?kind=ADJUSTMENT", nil, "", 200)
	if moves := history.list(t); len(moves) != 1 || moves[0]["delta"] != "-0.25" || moves[0]["reason"] != "hitung fisik" {
		t.Fatal(moves)
	}
	page, _ := manager.call(t, "GET", "stock-items?limit=1", nil, "", 200)
	if page.Pagination.Next == "" {
		t.Fatal("missing stock cursor")
	}
	manager.call(t, "GET", "stock-items?limit=1&cursor="+page.Pagination.Next, nil, "", 200)
}
