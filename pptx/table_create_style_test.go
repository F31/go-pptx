package pptx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAddTable_StructuredBordersAndFill(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Cells: []CellSpec{
			{
				Row: 0, Col: 0, Text: "A",
				Fill: &CellFillSpec{Color: ColorSpec{RGB: "ff0000"}},
				Borders: CellBordersSpec{
					Left: &BorderSpec{Width: 12700, Color: ColorSpec{RGB: "00ff00"}, Dash: "dash"},
					Top:  &BorderSpec{Width: 25400, Color: ColorSpec{Scheme: "accent1"}},
				},
				Margins: CellMargins{L: 91440},
				Anchor:  "ctr",
			},
			{Row: 0, Col: 1, Text: "B"},
			{Row: 1, Col: 0, Text: "C"},
			{Row: 1, Col: 1, Text: "D"},
		},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	if rows, _ := tb.RowCount(); rows != 2 {
		t.Fatalf("rows = %d, want 2", rows)
	}
	if cols, _ := tb.ColumnCount(); cols != 2 {
		t.Fatalf("cols = %d, want 2", cols)
	}
	cell, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell(0,0): %v", err)
	}
	st, _, err := cell.EffectiveCellStyle()
	if err != nil {
		t.Fatalf("EffectiveCellStyle: %v", err)
	}
	if !st.Fill.Resolved || st.Fill.Value.Color.RGB != "FF0000" {
		t.Fatalf("fill = %+v, want #FF0000", st.Fill)
	}
	if !st.Borders.Left.Resolved || st.Borders.Left.Value.Width != 12700 ||
		st.Borders.Left.Value.Color.RGB != "00FF00" {
		t.Fatalf("left border = %+v", st.Borders.Left)
	}
	if !st.Borders.Top.Resolved || st.Borders.Top.Value.Width != 25400 ||
		st.Borders.Top.Value.Color.Spec.Scheme != "accent1" {
		t.Fatalf("top border = %+v", st.Borders.Top)
	}
	if !st.Text.Resolved || st.Text.Value.Anchor != "ctr" || st.Text.Value.MarginLeft != 91440 {
		t.Fatalf("text = %+v", st.Text)
	}
	if got := cellText(t, cell); got != "A" {
		t.Fatalf("cell text = %q, want A", got)
	}

	// 直接读取 slide Part，检查样式写进了 XML。
	raw, ok := PartBytes(p, PartName(s.PartName()))
	if !ok {
		t.Fatal("slide part bytes unavailable")
	}
	xml := string(raw)
	for _, want := range []string{
		`<a:lnL w="12700">`,
		`<a:srgbClr val="00FF00"/>`,
		`<a:prstDash val="dash"/>`,
		`<a:schemeClr val="accent1"/>`,
		`<a:tcPr anchor="ctr" marL="91440">`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("table XML missing %q", want)
		}
	}
}

func TestAddTable_CreateTimeMerge(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Cells: []CellSpec{{Row: 0, Col: 0, RowSpan: 2, ColSpan: 2, Text: "merged"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	if rows, _ := tb.RowCount(); rows != 2 {
		t.Fatalf("rows = %d, want 2", rows)
	}
	if cols, _ := tb.ColumnCount(); cols != 2 {
		t.Fatalf("cols = %d, want 2", cols)
	}
	anchor, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell(0,0): %v", err)
	}
	gs, rs, err := anchor.Spans()
	if err != nil || gs != 2 || rs != 2 {
		t.Fatalf("anchor spans = %d,%d err=%v, want 2,2", gs, rs, err)
	}
	if got := cellText(t, anchor); got != "merged" {
		t.Fatalf("anchor text = %q", got)
	}
	for _, rc := range [][2]int{{0, 1}, {1, 0}, {1, 1}} {
		c, err := tb.Cell(rc[0], rc[1])
		if err != nil {
			t.Fatalf("Cell(%d,%d): %v", rc[0], rc[1], err)
		}
		ok, err := c.IsContinuation()
		if err != nil || !ok {
			t.Fatalf("Cell(%d,%d).IsContinuation = %v, %v", rc[0], rc[1], ok, err)
		}
	}

	// 重开后合并结构保持。
	reopened := tableWriteReopen(t, p)
	defer reopened.Close()
	s2, err := reopened.Slide(0)
	if err != nil {
		t.Fatalf("Slide(0): %v", err)
	}
	tb2 := tableFromSlide(t, s2)
	a2, err := tb2.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell(0,0) after reopen: %v", err)
	}
	gs2, rs2, err := a2.Spans()
	if err != nil || gs2 != 2 || rs2 != 2 {
		t.Fatalf("reopened spans = %d,%d err=%v", gs2, rs2, err)
	}
}

func TestAddTable_StructuredSparseFillsEmptyCells(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Cells: []CellSpec{{Row: 1, Col: 1, Text: "only"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	if rows, _ := tb.RowCount(); rows != 2 {
		t.Fatalf("rows = %d, want 2", rows)
	}
	if cols, _ := tb.ColumnCount(); cols != 2 {
		t.Fatalf("cols = %d, want 2", cols)
	}
	c, err := tb.Cell(1, 1)
	if err != nil {
		t.Fatalf("Cell(1,1): %v", err)
	}
	if got := cellText(t, c); got != "only" {
		t.Fatalf("text = %q", got)
	}
	c00, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell(0,0): %v", err)
	}
	if got := cellText(t, c00); got != "" {
		t.Fatalf("empty cell text = %q", got)
	}
}

func TestAddTable_StructuredValidation(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	cases := []struct {
		name string
		spec TableSpec
	}{
		{"rows-and-cells", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Rows: [][]string{{"a"}}, Cells: []CellSpec{{Text: "a"}}}},
		{"overlap", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{
			{Row: 0, Col: 0, RowSpan: 2, Text: "a"}, {Row: 1, Col: 0, Text: "b"},
		}}},
		{"negative-row", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Row: -1, Text: "a"}}}},
		{"negative-span", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Row: 0, Col: 0, RowSpan: -1, Text: "a"}}}},
		{"colwidths-mismatch", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a"}}, ColWidths: []int64{1, 2}}},
		{"rowheights-mismatch", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a"}}, RowHeights: []int64{1, 2}}},
		{"bad-anchor", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a", Anchor: "middle"}}}},
		{"empty-fill", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a", Fill: &CellFillSpec{}}}}},
		{"negative-margin", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a", Margins: CellMargins{L: -1}}}}},
		{"negative-border", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a", Borders: CellBordersSpec{Left: &BorderSpec{Width: -1}}}}}},
		{"negative-diagonal", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a", Borders: CellBordersSpec{TlToBr: &BorderSpec{Width: -1}}}}}},
		{"bad-rgb", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Cells: []CellSpec{{Text: "a", Fill: &CellFillSpec{Color: ColorSpec{RGB: "XYZ"}}}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.AddTable(context.Background(), tc.spec); !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("AddTable = %v, want ErrInvalidArgument", err)
			}
		})
	}
}

func TestAddTable_DiagonalBordersAndStyleID(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	const styleID = "{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}"
	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		FirstRow: true, StyleID: styleID,
		Cells: []CellSpec{
			{Row: 0, Col: 0, Text: "diag", Borders: CellBordersSpec{
				TlToBr: &BorderSpec{Width: 12700, Color: ColorSpec{RGB: "ff0000"}},
				BlToTr: &BorderSpec{Width: 6350, Color: ColorSpec{Scheme: "accent1"}},
			}},
			{Row: 0, Col: 1, Text: "plain"},
		},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	if got, err := tb.StyleID(); err != nil || got != styleID {
		t.Fatalf("StyleID = %q, %v", got, err)
	}
	cell, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell: %v", err)
	}
	st, _, err := cell.EffectiveCellStyle()
	if err != nil {
		t.Fatalf("EffectiveCellStyle: %v", err)
	}
	if !st.Borders.TlToBr.Resolved || st.Borders.TlToBr.Value.Width != 12700 || st.Borders.TlToBr.Value.Color.RGB != "FF0000" {
		t.Fatalf("TlToBr = %+v", st.Borders.TlToBr)
	}
	if !st.Borders.BlToTr.Resolved || st.Borders.BlToTr.Value.Color.Spec.Scheme != "accent1" {
		t.Fatalf("BlToTr = %+v", st.Borders.BlToTr)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	xml := string(raw)
	for _, want := range []string{
		`<a:tableStyleId>` + styleID + `</a:tableStyleId>`,
		`<a:lnTlToBr w="12700">`,
		`<a:lnBlToTr w="6350">`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("table XML missing %q", want)
		}
	}
	reopened := tableWriteReopen(t, p)
	defer reopened.Close()
	s2, _ := reopened.Slide(0)
	tb2 := tableFromSlide(t, s2)
	if got, err := tb2.StyleID(); err != nil || got != styleID {
		t.Fatalf("reopened StyleID = %q, %v", got, err)
	}
	c2, err := tb2.Cell(0, 0)
	if err != nil {
		t.Fatalf("reopened Cell: %v", err)
	}
	st2, _, err := c2.EffectiveCellStyle()
	if err != nil || !st2.Borders.TlToBr.Resolved || st2.Borders.TlToBr.Value.Width != 12700 {
		t.Fatalf("reopened TlToBr = %+v, %v", st2.Borders.TlToBr, err)
	}
}

func TestAddTable_RejectsInvalidStyleID(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	for _, id := range []string{"not-a-guid", "{XYZ}", "5C22544A-7EE6-4342-B048-85BDC9FD1C3A"} {
		_, err := s.AddTable(context.Background(), TableSpec{
			X: 0, Y: 0, Width: 100, Height: 100, StyleID: id,
			Rows: [][]string{{"a"}},
		})
		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("StyleID %q err = %v", id, err)
		}
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("invalid style id left residue")
	}
}

func TestTableEffectiveCellStylesBatch(t *testing.T) {
	p := tableDeck(t, tableFrame("4", "", []string{"1000", "1000"}, tableRow("500", tableCell("", "A")+tableCell("", "B"))), "")
	defer p.Close()
	tb := firstTable(t, p)
	batch, diags, err := tb.EffectiveCellStyles()
	if err != nil || len(batch) != 1 || len(batch[0]) != 2 || len(diags) != 1 {
		t.Fatalf("batch = %+v diags=%+v err=%v", batch, diags, err)
	}
	for c := 0; c < 2; c++ {
		cell, err := tb.Cell(0, c)
		if err != nil {
			t.Fatalf("Cell: %v", err)
		}
		want, _, err := cell.EffectiveCellStyle()
		if err != nil {
			t.Fatalf("EffectiveCellStyle: %v", err)
		}
		if batch[0][c].StyleID != want.StyleID || batch[0][c].Borders.Left.Value.Width != want.Borders.Left.Value.Width ||
			batch[0][c].Borders.Left.Value.Color.RGB != want.Borders.Left.Value.Color.RGB {
			t.Fatalf("cell %d batch=%+v want=%+v", c, batch[0][c], want)
		}
	}
}
