package main

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

type salesSheet struct {
	name           string
	headers        []string
	numericColumns []int // zero-based; other columns always contain literal text
	rows           [][]string
}
type salesWorkbook struct {
	filename string
	sheets   []salesSheet
}

func exportRows(r *catalogRequest, query string, args ...any) ([][]string, error) {
	rows, err := r.tx.Query(r.Context(), query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[[]string])
}
func exportSales(r *catalogRequest) (any, error) {
	f, _, err := reportFilter(r, false)
	if err != nil {
		return nil, err
	}
	totals, err := salesSummary(r, f)
	if err != nil {
		return nil, err
	}
	summarySheet := salesSheet{name: "Ringkasan", headers: []string{"Dari", "Sampai", "Zona waktu", "Filter metode", "Filter pengirim", "Metode", "Jumlah transaksi", "Omzet (Rp)"}, numericColumns: []int{6, 7}}
	for _, m := range append([]methodSummary{{Method: "Total", Count: totals.Count, Revenue: totals.Revenue}}, totals.ByMethod...) {
		summarySheet.rows = append(summarySheet.rows, []string{f.period.From, f.period.To, r.zone, f.method, f.sender, m.Method, strconv.FormatInt(m.Count, 10), m.Revenue})
	}
	transactions := salesSheet{name: "Transaksi", headers: []string{"Nomor transaksi", "Waktu konfirmasi (" + r.zone + ")", "Metode", "Nama pengirim", "Total (Rp)", "Kasir"}, numericColumns: []int{4}}
	localArgs := append(f.args(), r.zone)
	transactions.rows, err = exportRows(r, `SELECT ARRAY[sale_number,to_char(sort_time AT TIME ZONE $5,'YYYY-MM-DD HH24:MI:SS.US'),
		method,coalesce(sender_name,''),total_idr,confirmer_name] FROM (`+reportSalesRows+`) d ORDER BY sort_time DESC,sort_id DESC`, localArgs...)
	if err != nil {
		return nil, err
	}
	items := salesSheet{name: "Rincian Barang", headers: []string{"Nomor transaksi", "Produk", "Jumlah / berat", "Satuan", "Harga satuan (Rp)", "Subtotal (Rp)"}, numericColumns: []int{2, 4, 5}}
	items.rows, err = exportRows(r, `WITH selected AS (SELECT s.id,s.sale_number,s.confirmed_at`+successful+`)
		SELECT ARRAY[s.sale_number,i.product_name,trim_scale(i.quantity_sold)::text,i.sale_unit_label,trim_scale(i.unit_price)::text,i.subtotal_idr::text]
		FROM selected s JOIN pos.sale_items i ON i.sale_id=s.id ORDER BY s.confirmed_at DESC,s.id DESC,i.line_no`, f.args()...)
	if err != nil {
		return nil, err
	}
	cancellations := salesSheet{name: "Pembatalan", headers: []string{"Nomor transaksi", "Waktu pembatalan (" + r.zone + ")", "Metode", "Nominal asli (Rp)", "Alasan", "Pengelola"}, numericColumns: []int{3}}
	cancellations.rows, err = exportRows(r, `SELECT ARRAY[sale_number,to_char(sort_time AT TIME ZONE $5,'YYYY-MM-DD HH24:MI:SS.US'),
		method,original_total_idr,reason,canceller_name] FROM (`+cancellationRows+`) d ORDER BY sort_time DESC,sort_id DESC`, localArgs...)
	if err != nil {
		return nil, err
	}
	return &salesWorkbook{"Laporan_Penjualan_" + f.period.From + "_" + f.period.To + ".xlsx", []salesSheet{summarySheet, transactions, items, cancellations}}, nil
}

func writeExportCell(book *excelize.File, sheet, cell, value string, numeric bool) error {
	if numeric {
		digits := strings.Trim(strings.ReplaceAll(value, ".", ""), "0")
		if len(digits) <= 15 {
			// Excelize writes these PostgreSQL decimal strings as numeric cells
			// without converting them to float64 first.
			return book.SetCellDefault(sheet, cell, value)
		}
	}
	return book.SetCellStr(sheet, cell, value)
}

// Called after the read-only REPEATABLE READ transaction commits. Build the
// complete file before sending headers so XLSX failures can still return JSON.
func (x *salesWorkbook) respond(w http.ResponseWriter) error {
	book := excelize.NewFile()
	defer book.Close()
	for i, s := range x.sheets {
		if i == 0 {
			if err := book.SetSheetName("Sheet1", s.name); err != nil {
				return err
			}
		} else if _, err := book.NewSheet(s.name); err != nil {
			return err
		}
		for row := 0; row <= len(s.rows); row++ {
			values := s.headers
			if row > 0 {
				values = s.rows[row-1]
			}
			for col, v := range values {
				cell, err := excelize.CoordinatesToCellName(col+1, row+1)
				if err != nil {
					return err
				}
				if err := writeExportCell(book, s.name, cell, v, row > 0 && slices.Contains(s.numericColumns, col)); err != nil {
					return err
				}
			}
		}
	}
	buf, err := book.WriteToBuffer()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+x.filename+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	buf.WriteTo(w)
	return nil
}
