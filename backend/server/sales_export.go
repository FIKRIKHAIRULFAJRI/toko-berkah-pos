package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

const exportSheetName = "Laporan Penjualan"

var (
	idMonthsFull  = [12]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	idMonthsShort = [12]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
)

type exportItemRow struct {
	SaleNumber    string
	ConfirmedAt   string
	Method        string
	SenderName    string
	ConfirmerName string
	ProductName   string
	PricingMode   string
	WeighedKg     string
	Quantity      string
	UnitLabel     string
	UnitPrice     string
	Subtotal      string
}

type salesWorkbook struct {
	filename string
	period   reportPeriod
	totals   summary
	items    []exportItemRow
}

func formatExportPeriod(from, to string) string {
	start, err1 := time.Parse("2006-01-02", from)
	end, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil {
		if from == to {
			return from
		}
		return from + " â€“ " + to
	}
	if from == to {
		return fmt.Sprintf("%d %s %d", start.Day(), idMonthsFull[start.Month()-1], start.Year())
	}
	if start.Year() == end.Year() && start.Month() == end.Month() {
		return fmt.Sprintf("%d â€“ %d %s %d", start.Day(), end.Day(), idMonthsFull[end.Month()-1], end.Year())
	}
	if start.Year() == end.Year() {
		return fmt.Sprintf("%d %s â€“ %d %s %d", start.Day(), idMonthsFull[start.Month()-1], end.Day(), idMonthsFull[end.Month()-1], end.Year())
	}
	return fmt.Sprintf("%d %s %d â€“ %d %s %d", start.Day(), idMonthsFull[start.Month()-1], start.Year(), end.Day(), idMonthsFull[end.Month()-1], end.Year())
}

func formatExportMethod(code string) string {
	switch code {
	case "CASH":
		return "Tunai"
	case "TRANSFER":
		return "Transfer"
	default:
		return code
	}
}

func formatExportTime(t time.Time) string {
	return fmt.Sprintf("%d %s %d, %02d:%02d", t.Day(), idMonthsShort[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}

func exportSales(r *catalogRequest) (any, error) {
	f, _, err := reportFilter(r, false)
	if err != nil {
		return nil, err
	}
	if f.end.Sub(f.start) > 366*24*time.Hour {
		return nil, &problem{400, "INVALID_REQUEST", "Rentang tanggal ekspor maksimal 366 hari."}
	}
	totals, err := salesSummary(r, f)
	if err != nil {
		return nil, err
	}
	rows, err := r.tx.Query(r.Context(), `WITH selected AS (
		SELECT s.id,s.sale_number,s.confirmed_at,s.method,coalesce(s.sender_name,'') AS sender_name,s.confirmer_name`+successful+`)
		SELECT s.sale_number,s.confirmed_at AT TIME ZONE $5,s.method,s.sender_name,s.confirmer_name,
			i.product_name,p.pricing_mode,coalesce(trim_scale(i.weighed_kg)::text,''),
			trim_scale(i.quantity_sold)::text,i.sale_unit_label,trim_scale(i.unit_price)::text,i.subtotal_idr::text
		FROM selected s JOIN pos.sale_items i ON i.sale_id=s.id JOIN pos.products p ON p.id=i.product_id
		ORDER BY s.confirmed_at DESC,s.id DESC,i.line_no`, append(f.args(), r.zone)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []exportItemRow
	for rows.Next() {
		var row exportItemRow
		var localTime time.Time
		if err := rows.Scan(&row.SaleNumber, &localTime, &row.Method, &row.SenderName, &row.ConfirmerName,
			&row.ProductName, &row.PricingMode, &row.WeighedKg,
			&row.Quantity, &row.UnitLabel, &row.UnitPrice, &row.Subtotal); err != nil {
			return nil, err
		}
		row.ConfirmedAt = formatExportTime(localTime)
		items = append(items, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &salesWorkbook{
		filename: "Laporan_Penjualan_" + f.period.From + "_" + f.period.To + ".xlsx",
		period:   f.period,
		totals:   totals,
		items:    items,
	}, nil
}

func writeExportCell(book *excelize.File, sheet, cell, value string, numeric bool) error {
	if numeric {
		digits := strings.TrimLeft(strings.ReplaceAll(value, ".", ""), "0")
		if len(digits) <= 15 {
			// Excelize writes these PostgreSQL decimal strings as numeric cells
			// without converting them to float64 first.
			return book.SetCellDefault(sheet, cell, value)
		}
	}
	return book.SetCellStr(sheet, cell, value)
}

func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}

func thinBorders() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "D0D7DE", Style: 1},
		{Type: "top", Color: "D0D7DE", Style: 1},
		{Type: "right", Color: "D0D7DE", Style: 1},
		{Type: "bottom", Color: "D0D7DE", Style: 1},
	}
}

func (x *salesWorkbook) build() (*excelize.File, error) {
	book := excelize.NewFile()
	sheet := exportSheetName
	if err := book.SetSheetName("Sheet1", sheet); err != nil {
		book.Close()
		return nil, err
	}

	rpFmt := `"Rp"#,##0`
	borders := thinBorders()
	titleStyle, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "171923"},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	periodStyle, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "4A5568"},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	sectionStyle, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "171923"},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	headerLeft, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "171923"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E8F0FE"}, Pattern: 1},
		Border:    borders,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	headerRight, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "171923"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E8F0FE"}, Pattern: 1},
		Border:    borders,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	bodyText, err := book.NewStyle(&excelize.Style{
		Border:    borders,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	bodyNum, err := book.NewStyle(&excelize.Style{
		Border:    borders,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	bodyCurrency, err := book.NewStyle(&excelize.Style{
		Border:       borders,
		CustomNumFmt: &rpFmt,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	totalLabel, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "171923"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Border:    borders,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	totalNum, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "171923"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Border:    borders,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	totalCurrency, err := book.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 10, Color: "171923"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Border:       borders,
		CustomNumFmt: &rpFmt,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}
	emptyStyle, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Italic: true, Size: 10, Color: "64748B"},
		Border:    borders,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		book.Close()
		return nil, err
	}

	// Track max display width per column (1-based index 1..10).
	widths := [11]int{}
	track := func(col int, text string) {
		if n := utf8.RuneCountInString(text); n > widths[col] {
			widths[col] = n
		}
	}
	trackCurrency := func(col int, value string) {
		// Account for "Rp" prefix and thousand separators so Excel never shows ###.
		n := utf8.RuneCountInString(value)
		displayLen := n + 2 + (n / 3)
		if displayLen > widths[col] {
			widths[col] = displayLen
		}
	}

	// Title & period banner.
	_ = book.MergeCell(sheet, "A1", "J1")
	_ = book.SetCellStr(sheet, "A1", "LAPORAN PENJUALAN â€” TOKO BERKAH POS")
	_ = book.SetCellStyle(sheet, "A1", "J1", titleStyle)
	_ = book.SetRowHeight(sheet, 1, 26)

	_ = book.MergeCell(sheet, "A2", "J2")
	_ = book.SetCellStr(sheet, "A2", "Periode: "+formatExportPeriod(x.period.From, x.period.To))
	_ = book.SetCellStyle(sheet, "A2", "J2", periodStyle)
	_ = book.SetRowHeight(sheet, 2, 20)

	// Section 1: Ringkasan Omzet.
	_ = book.MergeCell(sheet, "A4", "C4")
	_ = book.SetCellStr(sheet, "A4", "RINGKASAN OMZET")
	_ = book.SetCellStyle(sheet, "A4", "C4", sectionStyle)
	_ = book.SetRowHeight(sheet, 4, 22)

	summaryHeaders := []struct {
		text  string
		style int
	}{
		{"Metode", headerLeft},
		{"Jumlah Transaksi", headerRight},
		{"Omzet", headerRight},
	}
	for col, h := range summaryHeaders {
		c := cellName(col+1, 5)
		_ = book.SetCellStr(sheet, c, h.text)
		_ = book.SetCellStyle(sheet, c, c, h.style)
		track(col+1, h.text)
	}
	_ = book.SetRowHeight(sheet, 5, 22)

	summaryRow := 6
	for _, m := range x.totals.ByMethod {
		label := formatExportMethod(m.Method)
		count := strconv.FormatInt(m.Count, 10)
		if err := writeExportCell(book, sheet, cellName(1, summaryRow), label, false); err != nil {
			book.Close()
			return nil, err
		}
		if err := writeExportCell(book, sheet, cellName(2, summaryRow), count, true); err != nil {
			book.Close()
			return nil, err
		}
		if err := writeExportCell(book, sheet, cellName(3, summaryRow), m.Revenue, true); err != nil {
			book.Close()
			return nil, err
		}
		_ = book.SetCellStyle(sheet, cellName(1, summaryRow), cellName(1, summaryRow), bodyText)
		_ = book.SetCellStyle(sheet, cellName(2, summaryRow), cellName(2, summaryRow), bodyNum)
		_ = book.SetCellStyle(sheet, cellName(3, summaryRow), cellName(3, summaryRow), bodyCurrency)
		_ = book.SetRowHeight(sheet, summaryRow, 20)
		track(1, label)
		track(2, count)
		trackCurrency(3, m.Revenue)
		summaryRow++
	}
	totalCount := strconv.FormatInt(x.totals.Count, 10)
	_ = book.SetCellStr(sheet, cellName(1, summaryRow), "TOTAL OMZET")
	if err := writeExportCell(book, sheet, cellName(2, summaryRow), totalCount, true); err != nil {
		book.Close()
		return nil, err
	}
	if err := writeExportCell(book, sheet, cellName(3, summaryRow), x.totals.Revenue, true); err != nil {
		book.Close()
		return nil, err
	}
	_ = book.SetCellStyle(sheet, cellName(1, summaryRow), cellName(1, summaryRow), totalLabel)
	_ = book.SetCellStyle(sheet, cellName(2, summaryRow), cellName(2, summaryRow), totalNum)
	_ = book.SetCellStyle(sheet, cellName(3, summaryRow), cellName(3, summaryRow), totalCurrency)
	_ = book.SetRowHeight(sheet, summaryRow, 22)
	track(1, "TOTAL OMZET")
	track(2, totalCount)
	trackCurrency(3, x.totals.Revenue)

	// Section 2: Rincian Penjualan.
	detailHeadingRow := summaryRow + 2
	_ = book.MergeCell(sheet, cellName(1, detailHeadingRow), cellName(10, detailHeadingRow))
	_ = book.SetCellStr(sheet, cellName(1, detailHeadingRow), "RINCIAN PENJUALAN")
	_ = book.SetCellStyle(sheet, cellName(1, detailHeadingRow), cellName(10, detailHeadingRow), sectionStyle)
	_ = book.SetRowHeight(sheet, detailHeadingRow, 22)

	detailHeaderRow := detailHeadingRow + 1
	detailHeaders := []struct {
		text  string
		style int
	}{
		{"No. Transaksi", headerLeft},
		{"Tanggal & Jam", headerLeft},
		{"Metode", headerLeft},
		{"Pengirim", headerLeft},
		{"Kasir", headerLeft},
		{"Nama Produk", headerLeft},
		{"Jumlah / Berat", headerRight},
		{"Satuan", headerLeft},
		{"Harga Satuan", headerRight},
		{"Subtotal", headerRight},
	}
	for col, h := range detailHeaders {
		c := cellName(col+1, detailHeaderRow)
		_ = book.SetCellStr(sheet, c, h.text)
		_ = book.SetCellStyle(sheet, c, c, h.style)
		track(col+1, h.text)
	}
	_ = book.SetRowHeight(sheet, detailHeaderRow, 22)

	rowIdx := detailHeaderRow + 1
	if len(x.items) == 0 {
		_ = book.MergeCell(sheet, cellName(1, rowIdx), cellName(10, rowIdx))
		_ = book.SetCellStr(sheet, cellName(1, rowIdx), "Tidak ada transaksi pada periode ini.")
		_ = book.SetCellStyle(sheet, cellName(1, rowIdx), cellName(10, rowIdx), emptyStyle)
		_ = book.SetRowHeight(sheet, rowIdx, 24)
		rowIdx++
	} else {
		for _, item := range x.items {
			sender := item.SenderName
			if strings.TrimSpace(sender) == "" {
				sender = "-"
			}
			method := formatExportMethod(item.Method)
			productName := item.ProductName
			unitPriceVal := item.UnitPrice
			unitPriceNumeric := true
			unitPriceCurrency := true
			unitPriceStyle := bodyCurrency
			if item.PricingMode == "WEIGHED" && item.WeighedKg != "" {
				productName = fmt.Sprintf("%s (%s kg)", item.ProductName, strings.ReplaceAll(item.WeighedKg, ".", ","))
			} else if item.PricingMode == "MANUAL" {
				unitPriceVal = "Harga eceran"
				unitPriceNumeric = false
				unitPriceCurrency = false
				unitPriceStyle = bodyText
			}
			cols := []struct {
				val      string
				numeric  bool
				currency bool
				style    int
			}{
				{item.SaleNumber, false, false, bodyText},
				{item.ConfirmedAt, false, false, bodyText},
				{method, false, false, bodyText},
				{sender, false, false, bodyText},
				{item.ConfirmerName, false, false, bodyText},
				{productName, false, false, bodyText},
				{item.Quantity, true, false, bodyNum},
				{item.UnitLabel, false, false, bodyText},
				{unitPriceVal, unitPriceNumeric, unitPriceCurrency, unitPriceStyle},
				{item.Subtotal, true, true, bodyCurrency},
			}
			for col, cv := range cols {
				c := cellName(col+1, rowIdx)
				if err := writeExportCell(book, sheet, c, cv.val, cv.numeric); err != nil {
					book.Close()
					return nil, err
				}
				_ = book.SetCellStyle(sheet, c, c, cv.style)
				if cv.currency {
					trackCurrency(col+1, cv.val)
				} else {
					track(col+1, cv.val)
				}
			}
			_ = book.SetRowHeight(sheet, rowIdx, 20)
			rowIdx++
		}
	}

	// Grand total row.
	_ = book.MergeCell(sheet, cellName(1, rowIdx), cellName(9, rowIdx))
	_ = book.SetCellStr(sheet, cellName(1, rowIdx), "TOTAL OMZET KESELURUHAN")
	if err := writeExportCell(book, sheet, cellName(10, rowIdx), x.totals.Revenue, true); err != nil {
		book.Close()
		return nil, err
	}
	_ = book.SetCellStyle(sheet, cellName(1, rowIdx), cellName(9, rowIdx), totalLabel)
	_ = book.SetCellStyle(sheet, cellName(10, rowIdx), cellName(10, rowIdx), totalCurrency)
	_ = book.SetRowHeight(sheet, rowIdx, 24)
	trackCurrency(10, x.totals.Revenue)

	// Auto-fit column widths with padding and sensible bounds.
	for col := 1; col <= 10; col++ {
		name, _ := excelize.ColumnNumberToName(col)
		w := float64(widths[col]) + 4
		if w < 10 {
			w = 10
		}
		if w > 42 {
			w = 42
		}
		_ = book.SetColWidth(sheet, name, name, w)
	}

	// Landscape print setup, fit all columns onto 1 page wide.
	orientation := "landscape"
	fitWidth := 1
	fitHeight := 0
	fitToPage := true
	_ = book.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fitToPage})
	_ = book.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Orientation: &orientation,
		FitToWidth:  &fitWidth,
		FitToHeight: &fitHeight,
	})

	return book, nil
}

// Called after the read-only REPEATABLE READ transaction commits. Build the
// complete file before sending headers so XLSX failures can still return JSON.
func (x *salesWorkbook) respond(w http.ResponseWriter) error {
	book, err := x.build()
	if err != nil {
		return err
	}
	defer book.Close()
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
