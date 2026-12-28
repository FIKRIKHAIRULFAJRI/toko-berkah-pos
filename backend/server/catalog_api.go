package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	notFound         = &problem{404, "NOT_FOUND", "Data tidak ditemukan."}
	catalogConflict  = &problem{409, "CATALOG_CONFLICT", "Konfigurasi katalog tidak kompatibel."}
	productNameTaken = &problem{409, "PRODUCT_NAME_TAKEN", "Nama produk sudah digunakan oleh produk lain."}
	productArchived  = &problem{409, "PRODUCT_ARCHIVED", "Produk sudah dihapus dari daftar dan tidak dapat diubah."}
	unitLocked       = &problem{409, "STOCK_UNIT_LOCKED", "Satuan stok telah digunakan."}
	saleUnitLimit    = &problem{409, "SALE_UNIT_LIMIT", "Produk hanya dapat memiliki satu metode penjualan."}
	decimalPattern   = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
)

// API numbers use strings. Normalize without rounding or floating point.
func decimal(s string, positive bool) (string, bool) {
	if !decimalPattern.MatchString(s) {
		return "", false
	}
	whole, frac, _ := strings.Cut(s, ".")
	whole = strings.TrimLeft(whole, "0")
	frac = strings.TrimRight(frac, "0")
	if len(whole) > 12 || len(frac) > 6 {
		return "", false
	}
	if whole == "" {
		whole = "0"
	}
	if frac != "" {
		return whole + "." + frac, true
	}
	return whole, !positive || whole != "0"
}

// Values retain the original JSON strings for the idempotency digest.
type fields map[string]any

func input(w http.ResponseWriter, r *http.Request, required, optional string) (fields, error) {
	var f fields
	if err := decode(w, r, &f); err != nil {
		return nil, err
	}
	if len(f) == 0 {
		return nil, invalid
	}
	allowed := strings.Fields(required + " " + optional)
	for k, v := range f {
		if !slices.Contains(allowed, k) {
			return nil, bad
		}
		if k == "is_active" {
			if _, ok := v.(bool); !ok {
				return nil, invalid
			}
			continue
		}
		s, ok := v.(string)
		if !ok || strings.ContainsRune(s, 0) {
			return nil, invalid
		}
		switch k {
		case "price_idr", "stock_factor", "quantity", "counted_quantity":
			if _, ok := decimal(s, k == "price_idr" || k == "stock_factor"); !ok {
				return nil, invalid
			}
		case "kind":
			if s != "THREAD" && s != "REGULAR" {
				return nil, invalid
			}
		case "pricing_mode":
			if s != "FIXED" && s != "MANUAL" && s != "WEIGHED" {
				return nil, invalid
			}
		case "expected_stock_revision":
			n, e := strconv.ParseInt(s, 10, 64)
			if e != nil || n < 0 || strconv.FormatInt(n, 10) != s {
				return nil, invalid
			}
		default:
			max := 80
			if k == "name" {
				max = 160
			}
			if k == "reason" {
				max = 500
			}
			if s = strings.TrimSpace(s); s == "" || utf8.RuneCountInString(s) > max {
				return nil, invalid
			}
		}
	}
	for _, k := range strings.Fields(required) {
		if _, ok := f[k]; !ok {
			return nil, invalid
		}
	}
	return f, nil
}
func (f fields) value(k string) any {
	v := f[k]
	s, ok := v.(string)
	if !ok {
		return v
	}
	switch k {
	case "price_idr", "stock_factor", "quantity", "counted_quantity":
		d, _ := decimal(s, false)
		return d
	default:
		return strings.TrimSpace(s)
	}
}

type catalogRequest struct {
	*http.Request
	w        http.ResponseWriter
	tx       pgx.Tx
	user     identity
	zone     string
	replay   bool
	status   int
	location string
}
type catalogAction func(*catalogRequest) (any, error)

func (a api) catalogRoutes(routes map[string]endpoint) {
	add := func(route string, managerOnly bool, status int, action catalogAction) {
		routes[route] = func(w http.ResponseWriter, r *http.Request) error {
			read := r.Method == "GET" || r.Method == "HEAD" || route == "POST /api/v1/sales/preview"
			opts := pgx.TxOptions{IsoLevel: pgx.ReadCommitted}
			if read {
				opts = pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
			}
			req := catalogRequest{Request: r, w: w, zone: a.timezone, status: status}
			var body any
			err := pgx.BeginTxFunc(r.Context(), a.pool, opts, func(tx pgx.Tx) error {
				u, err := current(r.Context(), tx, rawToken(r))
				if err != nil {
					return err
				}
				if managerOnly && u.Role != "MANAGER" {
					return forbidden
				}
				for _, key := range []string{"product", "unit", "item", "sale"} {
					if id := r.PathValue(key); id != "" && !positiveID(id) {
						return bad
					}
				}
				req.tx, req.user = tx, u
				body, err = action(&req)
				return err
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return notFound
			}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				switch pgErr.Code {
				case "23505":
					if pgErr.ConstraintName == "sales_bank_reference_uq" {
						return &problem{409, "BANK_REFERENCE_ALREADY_USED", "Referensi bank sudah dipakai."}
					}
					return catalogConflict
				case "23514", "22003", "22001":
					return invalid
				}
			}
			if err != nil {
				return err
			}
			if export, ok := body.(*salesWorkbook); ok {
				return export.respond(w)
			}
			if photo, ok := body.(productPhoto); ok {
				if r.URL.Query().Get("v") != "" {
					w.Header().Set("Cache-Control", "private, max-age=86400")
				}
				w.Header().Set("Content-Type", "image/jpeg")
				w.Header().Set("X-Content-Type-Options", "nosniff")
				_, err := w.Write(photo)
				return err
			}
			if req.replay {
				w.Header().Set("Idempotency-Replayed", "true")
			}
			if req.location != "" {
				w.Header().Set("Location", req.location)
			}
			if _, ok := body.(listResponse); !ok {
				body = map[string]any{"data": body}
			}
			respond(w, req.status, body)
			return nil
		}
	}
	add("GET /api/v1/products", false, 200, listProducts)
	add("GET /api/v1/products/{product}", false, 200, productDetail)
	add("GET /api/v1/products/{product}/photo", false, 200, readProductPhoto)
	add("PUT /api/v1/products/{product}/photo", true, 200, saveProductPhoto)
	add("POST /api/v1/products", true, 201, saveProduct)
	add("PATCH /api/v1/products/{product}", true, 200, saveProduct)
	add("DELETE /api/v1/products/{product}", true, 200, deleteProduct)
	add("POST /api/v1/products/{product}/sale-units", true, 201, saveUnit)
	add("PATCH /api/v1/products/{product}/sale-units/{unit}", true, 200, saveUnit)
	add("POST /api/v1/products/{product}/stock-items", true, 201, saveItem)
	add("PATCH /api/v1/products/{product}/stock-items/{item}", true, 200, saveItem)
	add("GET /api/v1/stock-items", true, 200, listStock)
	add("GET /api/v1/stock-items/{item}", true, 200, stockDetail)
	add("GET /api/v1/stock-items/{item}/movements", true, 200, listMovements)
	add("GET /api/v1/stock-movements", true, 200, listMovements)
	add("POST /api/v1/stock-items/{item}/opening", true, 200, stockWrite("OPENING"))
	add("POST /api/v1/stock-items/{item}/receipts", true, 201, stockWrite("RECEIPT"))
	add("POST /api/v1/stock-items/{item}/adjustments", true, 200, stockWrite("ADJUSTMENT"))
	add("POST /api/v1/sales/preview", false, 200, cashierOnly(previewSale))
	add("POST /api/v1/sales", false, 201, cashierOnly(createSale))
	add("GET /api/v1/sales", false, 200, listSales)
	add("GET /api/v1/sales/{sale}", false, 200, saleDetail)
	add("GET /api/v1/sales/operation-results/{key}", false, 200, operationResult)
	add("PUT /api/v1/sales/{sale}/items", false, 200, cashierOnly(changeSale("SALE_UPDATE_ITEMS", correctTransfer)))
	add("POST /api/v1/sales/{sale}/confirm-transfer", false, 200, cashierOrManager(changeSale("SALE_CONFIRM_TRANSFER", confirmTransfer)))
	add("POST /api/v1/sales/{sale}/cancel-pending-transfer", false, 200, cashierOrManager(changeSale("SALE_CANCEL_PENDING_TRANSFER", cancelPending)))
	add("POST /api/v1/sales/{sale}/cancel-success", true, 200, changeSale("SALE_CANCEL_SUCCESS", cancelSuccess))
	add("GET /api/v1/dashboard", false, 200, dashboard)
	add("GET /api/v1/dashboard/out-of-stock", false, 200, dashboardOutOfStock)
	add("GET /api/v1/reports/sales/summary", true, 200, reportSummary)
	add("GET /api/v1/reports/sales/transactions", true, 200, reportTransactions)
	add("GET /api/v1/reports/sales/products", true, 200, reportProducts)
	add("GET /api/v1/reports/sales/cancellations", true, 200, reportCancellations)
	add("GET /api/v1/reports/sales/export", true, 200, exportSales)
}
func (r *catalogRequest) jsonRow(query string, args ...any) (json.RawMessage, error) {
	var data json.RawMessage
	err := r.tx.QueryRow(r.Context(), query, args...).Scan(&data)
	return data, err
}
