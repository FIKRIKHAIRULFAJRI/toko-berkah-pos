package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
	"toko-berkah-pos/backend/internal/accounts"
)

func TestSalesReporting(t *testing.T) {
	dsn := os.Getenv("POS_REPORT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires empty migrated PostgreSQL 17 database")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid database configuration")
	}
	defer pool.Close()
	var runtime bool
	if err := pool.QueryRow(ctx, `SELECT current_user='pos_runtime' AND current_setting('server_version_num')::int/10000=17
		AND NOT has_schema_privilege(current_user,'pos','CREATE')`).Scan(&runtime); err != nil || !runtime {
		t.Fatal("requires non-owner pos_runtime on PG17", err)
	}
	pw := rand.Text()
	if err := accounts.Bootstrap(ctx, pool, accounts.Input{Username: "owner", DisplayName: "Owner", Password: pw}); err != nil {
		t.Fatal(err)
	}
	handler := routes(pool, config{origin: "https://pos.test", timezone: "Asia/Jakarta"})
	manager, cash := inventoryClient{handler: handler}, inventoryClient{handler: handler}
	manager.login(t, "owner", pw)
	manager.call(t, "POST", "users", fields{"username": "cash", "role": "CASHIER", "display_name": "Kasir", "password": pw}, "", 201)
	cash.login(t, "cash", pw)
	create := func(path string, data fields) string {
		t.Helper()
		r, _ := manager.call(t, "POST", path, data, "", 201)
		return r.object(t)["id"].(string)
	}
	product := create("products", fields{"kind": "REGULAR", "name": "Jarum"})
	path := "products/" + product
	create(path+"/stock-items", fields{"base_unit": "pcs"})
	unit := create(path+"/sale-units", fields{"label": "pcs", "price_idr": "1", "stock_factor": "1"})
	manager.call(t, "PATCH", path, fields{"is_active": true}, "", 200)
	thread := "products/" + create("products", fields{"kind": "THREAD", "name": "Benang"})
	for i := range 7 {
		id := create(thread+"/stock-items", fields{"base_unit": "g", "color_name": fmt.Sprint("Warna ", i)})
		if i == 6 {
			manager.call(t, "PATCH", thread+"/stock-items/"+id, fields{"is_active": false}, "", 200)
		}
	}
	manager.call(t, "PATCH", thread, fields{"is_active": true}, "", 200)
	inactive := "products/" + create("products", fields{"kind": "THREAD", "name": "Tidak aktif"})
	create(inactive+"/stock-items", fields{"base_unit": "g", "color_name": "Abu"})

	// Insert timestamped historical fixtures with the same non-owner role.
	// A confirmation and its items commit together. No system clock changes.
	const sender = "=RiNa_%"
	const secret = "BANK-PRIVATE-"
	type line struct{ name, unit, qty, price string }
	newSale := func(at, method, name, total string, lines ...line) string {
		t.Helper()
		var number string
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var id string
			err := tx.QueryRow(ctx, `WITH seq AS (SELECT nextval('pos.sales_id_seq') id)
				INSERT INTO pos.sales(id,sale_number,method,status,total_idr,created_by,created_at,confirmed_at,confirmed_by,confirmer_name,sender_name,bank_reference)
				OVERRIDING SYSTEM VALUE SELECT id,'TB-'||id,$1::text,'SUCCESS',$2,2,$3::timestamptz,$3,2,'Kasir',nullif($4,''),
				CASE WHEN $1='TRANSFER' THEN $5::text||id END FROM seq RETURNING id::text,sale_number`, method, total, at, name, secret).Scan(&id, &number)
			if err != nil {
				return err
			}
			for i, l := range lines {
				_, err := tx.Exec(ctx, `INSERT INTO pos.sale_items(sale_id,line_no,product_id,product_kind,sale_unit_id,product_name,sale_unit_label,quantity_sold,unit_price,subtotal_idr)
					VALUES($1,$2,$3,'REGULAR',$4,$5,$6,$7::text::numeric,$8::text::numeric,round($7::text::numeric*$8::text::numeric))`, id, i+1, product, unit, l.name, l.unit, l.qty, l.price)
				if err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return number
	}
	newSale("2026-03-01T16:59:59.999999Z", "CASH", "", "3", line{"Jarum", "pcs", "1", "3"})
	precise := newSale("2026-03-01T17:00:00Z", "TRANSFER", sender, "1234569125",
		line{"=Jarum lama", "pcs", "1234567890.123456", "0.000001"}, line{"Jarum terbaru", "pcs", "1", "1234567890.123456"})
	big := line{"Lusin", "lusin", "1000", "999999999999"}
	newSale("2026-03-02T00:00:00Z", "TRANSFER", sender, "999999999999000", big)
	newSale("2026-03-02T01:00:00Z", "TRANSFER", sender, "999999999999000", big)
	toCancel := newSale("2026-03-02T16:59:59.999999Z", "TRANSFER", sender, "7", line{"Jarum", "pcs", "1", "7"})
	newSale("2026-03-02T17:00:00Z", "CASH", "", "13", line{"Jarum", "pcs", "1", "13"})
	newSale("2026-03-02T17:00:01Z", "TRANSFER", "RiNaXX", "5", line{"Jarum", "pcs", "1", "5"})
	var oldest string
	for i := range 6 {
		var n string
		err := pool.QueryRow(ctx, `WITH seq AS (SELECT nextval('pos.sales_id_seq') id)
			INSERT INTO pos.sales(id,sale_number,method,status,total_idr,created_by,created_at)
			OVERRIDING SYSTEM VALUE SELECT id,'TB-'||id,'TRANSFER','PENDING_CONFIRMATION',1,2,
			(date_trunc('day',now() AT TIME ZONE 'Asia/Jakarta')-interval '1 day'+$1::integer*interval '1 minute') AT TIME ZONE 'Asia/Jakarta'
			FROM seq RETURNING sale_number`, i).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			oldest = n
		}
	}
	const mon = "date_from=2026-03-02&date_to=2026-03-02"
	const tue = "date_from=2026-03-03&date_to=2026-03-03"
	const both = "date_from=2026-03-02&date_to=2026-03-03"
	const reports = "reports/sales/"
	filter := "&method=TRANSFER&sender_name=" + url.QueryEscape("rINa_%")
	get := func(path string) inventoryResponse {
		t.Helper()
		r, _ := manager.call(t, "GET", path, nil, "", 200)
		if bytes.Contains(r.Data, []byte(secret)) || bytes.Contains(r.Data, []byte("bank_reference")) {
			t.Fatal("report disclosed bank reference")
		}
		return r
	}
	checkSummary := func(query string, count float64, revenue string) {
		t.Helper()
		report := get(reports + "summary?" + query).object(t)
		dash := get("dashboard?" + query).object(t)
		if report["sales_count"] != count || report["revenue_idr"] != revenue || !reflect.DeepEqual(map[string]any(report), dash["summary"]) {
			t.Fatal(report, dash["summary"])
		}
		trend := dash["trend"].([]any)
		if len(trend) != 1 || trend[0].(map[string]any)["revenue_idr"] != revenue {
			t.Fatal(trend)
		}
	}
	checkSummary(mon, 4, "2000001234567132")
	checkSummary(tue, 2, "18")
	// Record Tuesday's cancellation after observing Monday's original report.
	_, err = pool.Exec(ctx, `WITH changed AS (UPDATE pos.sales SET status='CANCELLED',revision=revision+1 WHERE sale_number=$1 RETURNING id)
		INSERT INTO pos.sale_cancellations(sale_id,previous_status,cancelled_at,cancelled_by,canceller_name,reason)
		SELECT id,'SUCCESS','2026-03-03T09:00:00+07',1,'Owner','=Manual' FROM changed`, toCancel)
	if err != nil {
		t.Fatal(err)
	}
	checkSummary(mon, 3, "2000001234567125")
	checkSummary(tue, 2, "18")
	if len(get(reports+"cancellations?"+mon).list(t)) != 0 || len(get(reports+"cancellations?"+tue).list(t)) != 1 {
		t.Fatal("wrong cancellation period")
	}
	dash, _ := cash.call(t, "GET", "dashboard", nil, "", 200)
	obj := dash.object(t)
	if obj["trend"] != nil || obj["summary"].(map[string]any)["revenue_idr"] != "0" {
		t.Fatal(obj)
	}
	pending := obj["pending_transfers"].(map[string]any)
	if pending["count"] != float64(6) || len(pending["items"].([]any)) != 5 || pending["items"].([]any)[0].(map[string]any)["sale_number"] != oldest {
		t.Fatal(pending)
	}
	out := obj["out_of_stock"].(map[string]any)
	if out["count"] != float64(7) || len(out["items"].([]any)) != 5 || len(obj["recent_sales"].([]any)) != 5 {
		t.Fatal(out)
	}
	o, _ := cash.call(t, "GET", "dashboard/out-of-stock?limit=5", nil, "", 200)
	o2, _ := cash.call(t, "GET", "dashboard/out-of-stock?limit=5&cursor="+o.Pagination.Next, nil, "", 200)
	if len(o2.list(t)) != 2 || o.list(t)[0]["product_name"] != "Benang" {
		t.Fatal("stock pagination")
	}
	if len(get("dashboard").object(t)["trend"].([]any)) != 7 {
		t.Fatal("default manager trend")
	}
	cash.call(t, "GET", "dashboard?"+mon, nil, "", 403)
	for _, op := range []string{"summary", "transactions", "products", "cancellations", "export"} {
		cash.call(t, "GET", reports+op+"?"+mon, nil, "", 403)
	}
	manager.call(t, "GET", reports+"summary?"+tue+"&method=CASH&sender_name=x", nil, "", 400)
	summary := get(reports + "summary?" + both + filter).object(t)
	transactions := get(reports + "transactions?" + both + filter).list(t)
	cancellations := get(reports + "cancellations?" + both + filter).list(t)
	if len(transactions) != 3 || len(cancellations) != 1 || cancellations[0]["sale_number"] != toCancel {
		t.Fatal(transactions, cancellations)
	}
	senderOnly := "&sender_name=" + url.QueryEscape("rINa_%")
	if !reflect.DeepEqual(transactions, get(reports+"transactions?"+both+senderOnly).list(t)) ||
		!reflect.DeepEqual(cancellations, get(reports+"cancellations?"+both+senderOnly).list(t)) {
		t.Fatal("sender filter must imply Transfer for sales and cancellations")
	}
	part := get(reports + "transactions?" + both + filter + "&limit=1")
	next := get(reports + "transactions?" + both + filter + "&limit=1&cursor=" + part.Pagination.Next)
	if next.list(t)[0]["id"] != transactions[1]["id"] {
		t.Fatal("transaction pagination")
	}
	manager.call(t, "GET", reports+"transactions?"+mon+filter+"&cursor="+part.Pagination.Next, nil, "", 400)
	prod := get(reports + "products?" + both + filter + "&limit=1")
	next = get(reports + "products?" + both + filter + "&limit=1&cursor=" + prod.Pagination.Next)
	if p := next.list(t)[0]; p["unit_label"] != "pcs" || p["quantity"] != "1234567891.123456" || p["product_name"] != "Jarum terbaru" {
		t.Fatal(p)
	}
	openBook := func(query string) *excelize.File {
		t.Helper()
		req := httptest.NewRequest("GET", "https://pos.test/api/v1/"+reports+"export?"+query, nil)
		req.AddCookie(manager.cookie)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Disposition"), "Laporan_Penjualan_") || !strings.Contains(w.Header().Get("Content-Type"), "spreadsheetml.sheet") {
			t.Fatal(w.Code, w.Body.String())
		}
		book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { book.Close() })
		if !slices.Equal(book.GetSheetList(), []string{"Ringkasan", "Transaksi", "Rincian Barang", "Pembatalan"}) {
			t.Fatal(book.GetSheetList())
		}
		for _, sheet := range book.GetSheetList() {
			rows, err := book.GetRows(sheet)
			raw, _ := json.Marshal(rows)
			if err != nil || bytes.Contains(raw, []byte(secret)) || bytes.Contains(raw, []byte("bank_reference")) {
				t.Fatal(sheet, err)
			}
		}
		return book
	}
	cell := func(book *excelize.File, sheet, axis string) string {
		t.Helper()
		v, err := book.GetCellValue(sheet, axis, excelize.Options{RawCellValue: true})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, q := range []string{mon, tue} {
		book := openBook(q)
		if cell(book, "Ringkasan", "H2") != get(reports + "summary?" + q).object(t)["revenue_idr"] {
			t.Fatal("Excel period revenue")
		}
		rows, _ := book.GetRows("Pembatalan")
		if len(rows) != 1+len(get(reports+"cancellations?"+q).list(t)) {
			t.Fatal("Excel cancellation period")
		}
	}
	book := openBook(both + filter)
	if cell(book, "Ringkasan", "H2") != summary["revenue_idr"] || cell(book, "Ringkasan", "G2") != "3" {
		t.Fatal(summary)
	}
	rows, _ := book.GetRows("Transaksi")
	if len(rows) != 1+len(transactions) {
		t.Fatal("export truncated")
	}
	for i, tx := range transactions {
		if rows[i+1][0] != tx["sale_number"] || rows[i+1][3] != tx["sender_name"] || cell(book, "Transaksi", fmt.Sprintf("E%d", i+2)) != tx["total_idr"] {
			t.Fatal(rows[i+1], tx)
		}
	}
	if cell(book, "Pembatalan", "A2") != cancellations[0]["sale_number"] || cell(book, "Pembatalan", "D2") != cancellations[0]["original_total_idr"] {
		t.Fatal(cancellations)
	}
	details, _ := book.GetRows("Rincian Barang")
	if len(details) != 5 || cell(book, "Rincian Barang", "A4") != precise || cell(book, "Rincian Barang", "C4") != "1234567890.123456" ||
		cell(book, "Rincian Barang", "E5") != "1234567890.123456" || cell(book, "Rincian Barang", "F4") != "1235" {
		t.Fatal(details)
	}
	row := 2
	for _, transaction := range transactions {
		sale, _ := manager.call(t, "GET", "sales/"+transaction["id"].(string), nil, "", 200)
		for _, raw := range sale.object(t)["items"].([]any) {
			item := raw.(map[string]any)
			expected := []any{transaction["sale_number"], item["product_name"], item["quantity"], item["unit_label"], item["unit_price_idr"], item["subtotal_idr"]}
			for col, value := range expected {
				axis, err := excelize.CoordinatesToCellName(col+1, row)
				if err != nil || cell(book, "Rincian Barang", axis) != value {
					t.Fatalf("item detail mismatch at %s: expected %v", axis, value)
				}
			}
			row++
		}
	}
	for _, c := range [][2]string{{"Ringkasan", "H2"}, {"Transaksi", "D2"}, {"Rincian Barang", "C4"}, {"Rincian Barang", "E5"}, {"Rincian Barang", "B4"}, {"Pembatalan", "E2"}} {
		typ, _ := book.GetCellType(c[0], c[1])
		formula, _ := book.GetCellFormula(c[0], c[1])
		if typ != excelize.CellTypeSharedString || formula != "" {
			t.Fatal(c, typ, formula)
		}
	}
	if typ, _ := book.GetCellType("Rincian Barang", "F4"); typ == excelize.CellTypeSharedString {
		t.Fatal("ordinary subtotal should be numeric")
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	today := time.Now().In(loc).Format(time.DateOnly)
	if obj["summary"].(map[string]any)["period"].(map[string]any)["date_from"] != today {
		t.Fatal("cashier period")
	}
}
