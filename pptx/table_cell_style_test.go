package pptx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCellExplicitStyleReadWrite(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Rows: [][]string{{"A", "B"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	cell, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell: %v", err)
	}
	if b, err := cell.Borders(); err != nil || b != (CellBordersSpec{}) {
		t.Fatalf("initial Borders = %+v, %v", b, err)
	}
	if f, err := cell.Fill(); err != nil || f != nil {
		t.Fatalf("initial Fill = %+v, %v", f, err)
	}
	if m, err := cell.Margins(); err != nil || m != (CellMargins{}) {
		t.Fatalf("initial Margins = %+v, %v", m, err)
	}
	if a, err := cell.Anchor(); err != nil || a != "" {
		t.Fatalf("initial Anchor = %q, %v", a, err)
	}

	borders := CellBordersSpec{
		Left:   &BorderSpec{Width: 12700, Color: ColorSpec{RGB: "00ff00"}, Dash: "dash"},
		Bottom: &BorderSpec{Width: 6350, Color: ColorSpec{Scheme: "accent1"}},
		TlToBr: &BorderSpec{Width: 25400, Color: ColorSpec{RGB: "ff0000"}},
	}
	if err := cell.SetBorders(borders); err != nil {
		t.Fatalf("SetBorders: %v", err)
	}
	if err := cell.SetFill(&CellFillSpec{Color: ColorSpec{Scheme: "accent1"}}); err != nil {
		t.Fatalf("SetFill: %v", err)
	}
	margins := CellMargins{L: 91440, T: 45720, R: 182880, B: 22860}
	if err := cell.SetMargins(margins); err != nil {
		t.Fatalf("SetMargins: %v", err)
	}
	if err := cell.SetAnchor("ctr"); err != nil {
		t.Fatalf("SetAnchor: %v", err)
	}

	gotB, err := cell.Borders()
	if err != nil {
		t.Fatalf("Borders after: %v", err)
	}
	if gotB.Left == nil || gotB.Left.Width != 12700 || gotB.Left.Color.RGB != "00FF00" || gotB.Left.Dash != "dash" {
		t.Fatalf("Left = %+v", gotB.Left)
	}
	if gotB.Bottom == nil || gotB.Bottom.Color.Scheme != "accent1" || gotB.Right != nil {
		t.Fatalf("Bottom/Right = %+v / %+v", gotB.Bottom, gotB.Right)
	}
	if gotB.TlToBr == nil || gotB.TlToBr.Width != 25400 || gotB.BlToTr != nil {
		t.Fatalf("diagonals = %+v / %+v", gotB.TlToBr, gotB.BlToTr)
	}
	gotF, err := cell.Fill()
	if err != nil || gotF == nil || gotF.Color.Scheme != "accent1" {
		t.Fatalf("Fill after = %+v, %v", gotF, err)
	}
	if gotM, err := cell.Margins(); err != nil || gotM != margins {
		t.Fatalf("Margins after = %+v, %v; want %+v", gotM, err, margins)
	}
	if gotA, err := cell.Anchor(); err != nil || gotA != "ctr" {
		t.Fatalf("Anchor after = %q, %v", gotA, err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	xml := string(raw)
	for _, want := range []string{
		`<a:lnL w="12700">`, `<a:prstDash val="dash"/>`, `<a:lnTlToBr w="25400">`,
		`<a:solidFill><a:schemeClr val="accent1"/></a:solidFill>`,
		`anchor="ctr"`, `marL="91440"`, `marB="22860"`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("cell XML missing %q", want)
		}
	}

	reopened := tableWriteReopen(t, p)
	defer reopened.Close()
	s2, _ := reopened.Slide(0)
	cell2, err := tableFromSlide(t, s2).Cell(0, 0)
	if err != nil {
		t.Fatalf("reopened Cell: %v", err)
	}
	if b, err := cell2.Borders(); err != nil || b.Left == nil || b.Left.Dash != "dash" {
		t.Fatalf("reopened Borders = %+v, %v", b, err)
	}
	if f, err := cell2.Fill(); err != nil || f == nil || f.Color.Scheme != "accent1" {
		t.Fatalf("reopened Fill = %+v, %v", f, err)
	}
	if m, err := cell2.Margins(); err != nil || m != margins {
		t.Fatalf("reopened Margins = %+v, %v", m, err)
	}
	if a, err := cell2.Anchor(); err != nil || a != "ctr" {
		t.Fatalf("reopened Anchor = %q, %v", a, err)
	}

	if err := cell.SetBorders(CellBordersSpec{}); err != nil {
		t.Fatalf("clear Borders: %v", err)
	}
	if err := cell.SetFill(nil); err != nil {
		t.Fatalf("clear Fill: %v", err)
	}
	if err := cell.SetMargins(CellMargins{}); err != nil {
		t.Fatalf("clear Margins: %v", err)
	}
	if err := cell.SetAnchor(""); err != nil {
		t.Fatalf("clear Anchor: %v", err)
	}
	if b, err := cell.Borders(); err != nil || b != (CellBordersSpec{}) {
		t.Fatalf("cleared Borders = %+v, %v", b, err)
	}
	if f, err := cell.Fill(); err != nil || f != nil {
		t.Fatalf("cleared Fill = %+v, %v", f, err)
	}
	if m, err := cell.Margins(); err != nil || m != (CellMargins{}) {
		t.Fatalf("cleared Margins = %+v, %v", m, err)
	}
	if a, err := cell.Anchor(); err != nil || a != "" {
		t.Fatalf("cleared Anchor = %q, %v", a, err)
	}
	raw, _ = PartBytes(p, PartName(s.PartName()))
	xml = string(raw)
	for _, bad := range []string{`<a:lnL`, `<a:lnTlToBr`, `<a:schemeClr val="accent1"/>`, `anchor="ctr"`, `marL=`} {
		if strings.Contains(xml, bad) {
			t.Errorf("cleared cell still contains %q", bad)
		}
	}
}

func TestCellExplicitStyleFromStructuredSpec(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Cells: []CellSpec{{
			Text:    "A",
			Anchor:  "b",
			Margins: CellMargins{L: 1234, B: 5678},
			Fill:    &CellFillSpec{Color: ColorSpec{RGB: "abcdef"}},
			Borders: CellBordersSpec{
				Right:  &BorderSpec{Width: 12700, Color: ColorSpec{RGB: "112233"}},
				BlToTr: &BorderSpec{Width: 6350, Color: ColorSpec{Scheme: "accent2"}},
			},
		}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	cell, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell: %v", err)
	}
	b, err := cell.Borders()
	if err != nil || b.Right == nil || b.Right.Width != 12700 || b.Right.Color.RGB != "112233" || b.BlToTr == nil {
		t.Fatalf("Borders = %+v, %v", b, err)
	}
	if f, err := cell.Fill(); err != nil || f == nil || f.Color.RGB != "ABCDEF" {
		t.Fatalf("Fill = %+v, %v", f, err)
	}
	if m, err := cell.Margins(); err != nil || m.L != 1234 || m.B != 5678 {
		t.Fatalf("Margins = %+v, %v", m, err)
	}
	if a, err := cell.Anchor(); err != nil || a != "b" {
		t.Fatalf("Anchor = %q, %v", a, err)
	}
	if err := cell.SetBorders(CellBordersSpec{Top: &BorderSpec{Width: 12700, Color: ColorSpec{RGB: "445566"}}}); err != nil {
		t.Fatalf("SetBorders on existing tcPr: %v", err)
	}
	if b, err := cell.Borders(); err != nil || b.Top == nil || b.Right != nil || b.BlToTr != nil {
		t.Fatalf("replaced Borders = %+v, %v", b, err)
	}
	if err := cell.SetFill(&CellFillSpec{Color: ColorSpec{RGB: "778899"}}); err != nil {
		t.Fatalf("SetFill on existing tcPr: %v", err)
	}
	if f, err := cell.Fill(); err != nil || f == nil || f.Color.RGB != "778899" {
		t.Fatalf("replaced Fill = %+v, %v", f, err)
	}
	if err := cell.SetBorders(CellBordersSpec{}); err != nil {
		t.Fatalf("clear Borders: %v", err)
	}
	if err := cell.SetBorders(CellBordersSpec{Left: &BorderSpec{Width: 12700}}); err != nil {
		t.Fatalf("SetBorders before fill: %v", err)
	}
	if b, err := cell.Borders(); err != nil || b.Left == nil || b.Top != nil {
		t.Fatalf("Borders before fill = %+v, %v", b, err)
	}
}

func TestCellExplicitStyleRejectsInvalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 100, Height: 100,
		Rows: [][]string{{"A"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	cell, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell: %v", err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	cases := []func() error{
		func() error { return cell.SetBorders(CellBordersSpec{Left: &BorderSpec{Width: -1}}) },
		func() error { return cell.SetBorders(CellBordersSpec{Left: &BorderSpec{Width: 1, Dash: "bad dash"}}) },
		func() error {
			return cell.SetBorders(CellBordersSpec{Left: &BorderSpec{Width: 1, Color: ColorSpec{RGB: "XYZ"}}})
		},
		func() error { return cell.SetFill(&CellFillSpec{}) },
		func() error {
			return cell.SetFill(&CellFillSpec{Color: ColorSpec{RGB: "FF0000", Scheme: "accent1"}})
		},
		func() error { return cell.SetMargins(CellMargins{L: -1}) },
		func() error { return cell.SetAnchor("middle") },
	}
	for i, fn := range cases {
		if err := fn(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("case %d err = %v, want ErrInvalidArgument", i, err)
		}
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("invalid explicit cell style left residue")
	}
}

func TestCellExplicitStyleMissingTcPr(t *testing.T) {
	body := strings.Replace(tableFrame("4", "", []string{"1000"}, tableRow("500", tableCell("", "A"))), `<a:tcPr/>`, "", 1)
	p := tableDeck(t, body, "")
	defer p.Close()
	cell, err := firstTable(t, p).Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell: %v", err)
	}
	if b, err := cell.Borders(); err != nil || b != (CellBordersSpec{}) {
		t.Fatalf("missing-tcPr Borders = %+v, %v", b, err)
	}
	if f, err := cell.Fill(); err != nil || f != nil {
		t.Fatalf("missing-tcPr Fill = %+v, %v", f, err)
	}
	if m, err := cell.Margins(); err != nil || m != (CellMargins{}) {
		t.Fatalf("missing-tcPr Margins = %+v, %v", m, err)
	}
	if a, err := cell.Anchor(); err != nil || a != "" {
		t.Fatalf("missing-tcPr Anchor = %q, %v", a, err)
	}

	if err := cell.SetMargins(CellMargins{L: 100, T: 200}); err != nil {
		t.Fatalf("SetMargins: %v", err)
	}
	if err := cell.SetAnchor("b"); err != nil {
		t.Fatalf("SetAnchor: %v", err)
	}
	if err := cell.SetBorders(CellBordersSpec{Left: &BorderSpec{Width: 12700, Color: ColorSpec{RGB: "00ff00"}}}); err != nil {
		t.Fatalf("SetBorders: %v", err)
	}
	if err := cell.SetFill(&CellFillSpec{Color: ColorSpec{RGB: "010203"}}); err != nil {
		t.Fatalf("SetFill: %v", err)
	}
	if b, err := cell.Borders(); err != nil || b.Left == nil || b.Left.Width != 12700 {
		t.Fatalf("created-tcPr Borders = %+v, %v", b, err)
	}
	if f, err := cell.Fill(); err != nil || f == nil || f.Color.RGB != "010203" {
		t.Fatalf("created-tcPr Fill = %+v, %v", f, err)
	}
	if m, err := cell.Margins(); err != nil || m.L != 100 || m.T != 200 {
		t.Fatalf("created-tcPr Margins = %+v, %v", m, err)
	}
	if a, err := cell.Anchor(); err != nil || a != "b" {
		t.Fatalf("created-tcPr Anchor = %q, %v", a, err)
	}
}
