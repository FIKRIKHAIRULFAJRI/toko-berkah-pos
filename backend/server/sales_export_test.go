package server

import (
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestFormatExportPeriod(t *testing.T) {
	cases := [][3]string{
		{"2026-12-25", "2026-12-25", "25 Desember 2026"},
		{"2026-12-20", "2026-12-25", "20 â€“ 25 Desember 2026"},
		{"2026-11-28", "2026-12-02", "28 November â€“ 2 Desember 2026"},
		{"2026-12-28", "2027-01-02", "28 Desember 2026 â€“ 2 Januari 2027"},
	}
	for _, c := range cases {
		if got := formatExportPeriod(c[0], c[1]); got != c[2] {
			t.Errorf("formatExportPeriod(%q, %q) = %q; want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestSalesWorkbookBuildPopulated(t *testing.T) {
	wb := &salesWorkbook{
		filename: "Laporan_Penjualan_2026-12-25_2026-12-25.xlsx",
		period:   reportPeriod{From: "2026-12-25", To: "2026-12-25"},
		totals: summary{
			Count:   2,
			Revenue: "48000",
			ByMethod: []methodSummary{
				{Method: "CASH", Count: 1, Revenue: "15000"},
				{Method: "TRANSFER", Count: 1, Revenue: "33000"},
			},
		},
		items: []exportItemRow{
			{
				SaleNumber: "TB-11", ConfirmedAt: "25 Des 2026, 20:55", Method: "TRANSFER",
				SenderName: "=Budi", ConfirmerName: "Kasir A", ProductName: "Benang Top Hitam 155",
				Quantity: "1234567890.123456", UnitLabel: "g", UnitPrice: "3000", Subtotal: "33000",
			},
			{
				SaleNumber: "TB-10", ConfirmedAt: "25 Des 2026, 20:40", Method: "CASH",
				SenderName: "", ConfirmerName: "Kasir A", ProductName: "Jarum Jahit No. 11",
				Quantity: "3", UnitLabel: "pak", UnitPrice: "5000", Subtotal: "15000",
			},
		},
	}
	book, err := wb.build()
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	sheets := book.GetSheetList()
	if len(sheets) != 1 || sheets[0] != "Laporan Penjualan" {
		t.Fatalf("sheets = %v; want [Laporan Penjualan]", sheets)
	}
	sheet := sheets[0]
	raw := func(cell string) string {
		t.Helper()
		v, err := book.GetCellValue(sheet, cell, excelize.Options{RawCellValue: true})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if raw("A1") != "LAPORAN PENJUALAN â€” TOKO BERKAH POS" {
		t.Fatalf("A1 = %q", raw("A1"))
	}
	if raw("A2") != "Periode: 25 Desember 2026" {
		t.Fatalf("A2 = %q", raw("A2"))
	}
	if raw("A6") != "Tunai" || raw("B6") != "1" || raw("C6") != "15000" {
		t.Fatalf("cash summary = %q %q %q", raw("A6"), raw("B6"), raw("C6"))
	}
	if raw("A7") != "Transfer" || raw("B7") != "1" || raw("C7") != "33000" {
		t.Fatalf("transfer summary = %q %q %q", raw("A7"), raw("B7"), raw("C7"))
	}
	if raw("A8") != "TOTAL OMZET" || raw("B8") != "2" || raw("C8") != "48000" {
		t.Fatalf("total summary = %q %q %q", raw("A8"), raw("B8"), raw("C8"))
	}
	if raw("A12") != "TB-11" || raw("C12") != "Transfer" || raw("D12") != "=Budi" || raw("G12") != "1234567890.123456" || raw("J12") != "33000" {
		t.Fatalf("row 12 unexpected: %q %q %q %q %q", raw("A12"), raw("C12"), raw("D12"), raw("G12"), raw("J12"))
	}
	if f, _ := book.GetCellFormula(sheet, "D12"); f != "" {
		t.Fatalf("D12 must not be a formula: %q", f)
	}
	if raw("C13") != "Tunai" || raw("D13") != "-" || raw("J13") != "15000" {
		t.Fatalf("row 13 unexpected: %q %q %q", raw("C13"), raw("D13"), raw("J13"))
	}
	if raw("A14") != "TOTAL OMZET KESELURUHAN" || raw("J14") != "48000" {
		t.Fatalf("grand total = %q %q", raw("A14"), raw("J14"))
	}
}

func TestSalesWorkbookBuildEmpty(t *testing.T) {
	wb := &salesWorkbook{
		filename: "Laporan_Penjualan_2026-12-25_2026-12-25.xlsx",
		period:   reportPeriod{From: "2026-12-25", To: "2026-12-25"},
		totals: summary{
			Count:   0,
			Revenue: "0",
			ByMethod: []methodSummary{
				{Method: "CASH", Count: 0, Revenue: "0"},
				{Method: "TRANSFER", Count: 0, Revenue: "0"},
			},
		},
	}
	book, err := wb.build()
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	v, err := book.GetCellValue("Laporan Penjualan", "A12", excelize.Options{RawCellValue: true})
	if err != nil || v != "Tidak ada transaksi pada periode ini." {
		t.Fatalf("A12 = %q err=%v", v, err)
	}
	total, err := book.GetCellValue("Laporan Penjualan", "J13", excelize.Options{RawCellValue: true})
	if err != nil || total != "0" {
		t.Fatalf("J13 = %q err=%v", total, err)
	}
}

func TestWriteExportCellTrailingZerosPrecision(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := writeExportCell(book, "Sheet1", "A1", "99999999999999900", true); err != nil {
		t.Fatal(err)
	}
	typ, err := book.GetCellType("Sheet1", "A1")
	if err != nil || typ != excelize.CellTypeSharedString {
		t.Fatalf("17-digit trailing-zero integer must be string, got type=%v err=%v", typ, err)
	}
	got, err := book.GetCellValue("Sheet1", "A1", excelize.Options{RawCellValue: true})
	if err != nil || got != "99999999999999900" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestSalesWorkbookBuildManualAndWeighed(t *testing.T) {
	wb := &salesWorkbook{
		filename: "Laporan_Penjualan_2026-12-27_2026-12-27.xlsx",
		period:   reportPeriod{From: "2026-12-27", To: "2026-12-27"},
		totals: summary{
			Count:   2,
			Revenue: "65000",
			ByMethod: []methodSummary{
				{Method: "CASH", Count: 2, Revenue: "65000"},
				{Method: "TRANSFER", Count: 0, Revenue: "0"},
			},
		},
		items: []exportItemRow{
			{
				SaleNumber: "TB-21", ConfirmedAt: "27 Des 2026, 10:15", Method: "CASH",
				ConfirmerName: "Kasir A", ProductName: "Benang Kiloan (Merah) (0,5 kg)",
				Quantity: "2", UnitLabel: "pcs", UnitPrice: "80000", Subtotal: "40000",
			},
			{
				SaleNumber: "TB-20", ConfirmedAt: "27 Des 2026, 10:00", Method: "CASH",
				ConfirmerName: "Kasir A", ProductName: "Jarum Eceran",
				Quantity: "5", UnitLabel: "pcs", UnitPrice: "25000", Subtotal: "25000",
			},
		},
	}
	book, err := wb.build()
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	raw := func(cell string) string {
		t.Helper()
		v, err := book.GetCellValue("Laporan Penjualan", cell, excelize.Options{RawCellValue: true})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if raw("F12") != "Benang Kiloan (Merah) (0,5 kg)" || raw("G12") != "2" || raw("H12") != "pcs" || raw("I12") != "80000" || raw("J12") != "40000" {
		t.Fatalf("weighed row mismatch: %q %q %q %q %q", raw("F12"), raw("G12"), raw("H12"), raw("I12"), raw("J12"))
	}
	if raw("F13") != "Jarum Eceran" || raw("G13") != "5" || raw("I13") != "25000" || raw("J13") != "25000" {
		t.Fatalf("manual row mismatch: %q %q %q %q", raw("F13"), raw("G13"), raw("I13"), raw("J13"))
	}
	if raw("J14") != "65000" {
		t.Fatalf("grand total = %q, want 65000", raw("J14"))
	}
}
