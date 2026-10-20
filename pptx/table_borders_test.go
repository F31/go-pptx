package pptx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAssignGridBorders(t *testing.T) {
	style := func(w EMU) BorderSpec {
		return BorderSpec{Width: w, Color: ColorSpec{RGB: "000000"}}
	}
	g, err := AssignGridBorders(2, 2, []GridEdge{
		{Vertical: true, Index: 0, From: 0, To: 2, Border: style(12700)},
		{Vertical: true, Index: 2, From: 0, To: 2, Border: style(12700)},
		{Vertical: true, Index: 1, From: 0, To: 2, Border: style(25400)},
		{Index: 0, From: 0, To: 2, Border: style(12700)},
		{Index: 2, From: 0, To: 2, Border: style(12700)},
		{Index: 1, From: 0, To: 2, Border: style(25400)},
	})
	if err != nil {
		t.Fatalf("AssignGridBorders: %v", err)
	}
	if g.Rows != 2 || g.Cols != 2 {
		t.Fatalf("grid = %dx%d", g.Rows, g.Cols)
	}
	nonNil := 0
	count := func(b *BorderSpec) {
		if b != nil {
			nonNil++
		}
	}
	for r := 0; r < 2; r++ {
		for c := 0; c < 2; c++ {
			b := g.At(r, c)
			count(b.Left)
			count(b.Right)
			count(b.Top)
			count(b.Bottom)
		}
	}
	// 2x2 的完整网格：纵向 3 条边界 × 2 行 + 横向 3 条 × 2 列 = 12 段。
	if nonNil != 12 {
		t.Fatalf("non-nil sides = %d, want 12 (each geometric edge exactly once)", nonNil)
	}
	// 内部纵向边界 c=1 归右侧单元格左边。
	if g.At(0, 0).Right != nil || g.At(0, 1).Left == nil {
		t.Fatalf("internal vertical edge assignment wrong: left=%+v right=%+v", g.At(0, 0).Right, g.At(0, 1).Left)
	}
	if got := g.At(0, 1).Left.Width; got != 25400 {
		t.Fatalf("internal left width = %d, want 25400", got)
	}
	// 内部横向边界 r=1 归下方单元格顶边。
	if g.At(0, 0).Bottom != nil || g.At(1, 0).Top == nil {
		t.Fatalf("internal horizontal edge assignment wrong")
	}
	if got := g.At(1, 0).Top.Width; got != 25400 {
		t.Fatalf("internal top width = %d, want 25400", got)
	}
	// 外边归属。
	if g.At(0, 0).Left == nil || g.At(0, 1).Right == nil || g.At(0, 0).Top == nil || g.At(1, 1).Bottom == nil {
		t.Fatal("outer edge missing")
	}
}

func TestAssignGridBordersErrors(t *testing.T) {
	cases := []struct {
		name string
		rows int
		cols int
		edge []GridEdge
		want error
	}{
		{"zero-grid", 0, 2, nil, ErrInvalidArgument},
		{"out-of-range", 2, 2, []GridEdge{{Vertical: true, Index: 3, From: 0, To: 2}}, ErrValidationFailed},
		{"empty-range", 2, 2, []GridEdge{{Vertical: true, Index: 1, From: 1, To: 1}}, ErrValidationFailed},
		{"duplicate", 2, 2, []GridEdge{
			{Vertical: true, Index: 1, From: 0, To: 2},
			{Vertical: true, Index: 1, From: 1, To: 2},
		}, ErrValidationFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := AssignGridBorders(tc.rows, tc.cols, tc.edge)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestAssignGridBordersFeedsAddTable(t *testing.T) {
	g, err := AssignGridBorders(2, 2, []GridEdge{
		{Vertical: true, Index: 0, From: 0, To: 2, Border: BorderSpec{Width: 12700, Color: ColorSpec{RGB: "000000"}}},
		{Vertical: true, Index: 2, From: 0, To: 2, Border: BorderSpec{Width: 12700, Color: ColorSpec{RGB: "000000"}}},
		{Vertical: true, Index: 1, From: 0, To: 2, Border: BorderSpec{Width: 12700, Color: ColorSpec{RGB: "000000"}}},
		{Index: 0, From: 0, To: 2, Border: BorderSpec{Width: 12700, Color: ColorSpec{RGB: "000000"}}},
		{Index: 2, From: 0, To: 2, Border: BorderSpec{Width: 12700, Color: ColorSpec{RGB: "000000"}}},
		{Index: 1, From: 0, To: 2, Border: BorderSpec{Width: 12700, Color: ColorSpec{RGB: "000000"}}},
	})
	if err != nil {
		t.Fatalf("AssignGridBorders: %v", err)
	}
	cells := make([]CellSpec, 0, 4)
	for r := 0; r < 2; r++ {
		for c := 0; c < 2; c++ {
			cells = append(cells, CellSpec{Row: r, Col: c, Text: "x", Borders: g.At(r, c)})
		}
	}
	p, s := createSlide(t)
	defer p.Close()
	if _, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000, Cells: cells,
	}); err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	raw, ok := PartBytes(p, PartName(s.PartName()))
	if !ok {
		t.Fatal("slide part bytes unavailable")
	}
	// 12 段边界各写一次；不得出现同一几何边的双写。
	if got := strings.Count(string(raw), "<a:ln"); got != 12 {
		t.Fatalf("border line count = %d, want 12", got)
	}
}

func TestGridBordersAtOutOfRange(t *testing.T) {
	g := GridBorders{Rows: 1, Cols: 1, cells: []CellBordersSpec{{Left: &BorderSpec{Width: 1}}}}
	if got := g.At(-1, 0); got != (CellBordersSpec{}) {
		t.Fatalf("At(-1,0) = %+v, want zero", got)
	}
	if got := g.At(1, 0); got != (CellBordersSpec{}) {
		t.Fatalf("At(1,0) = %+v, want zero", got)
	}
	if got := g.At(0, 0); got.Left == nil {
		t.Fatal("At(0,0).Left = nil")
	}
}

func TestGridBordersApplyToCellsMerged(t *testing.T) {
	style := func(w EMU) BorderSpec {
		return BorderSpec{Width: w, Color: ColorSpec{RGB: "000000"}}
	}
	g, err := AssignGridBorders(2, 2, []GridEdge{
		{Vertical: true, Index: 0, From: 0, To: 2, Border: style(12700)},
		{Vertical: true, Index: 2, From: 0, To: 2, Border: style(12700)},
		{Vertical: true, Index: 1, From: 0, To: 2, Border: style(25400)},
		{Index: 0, From: 0, To: 2, Border: style(12700)},
		{Index: 2, From: 0, To: 2, Border: style(12700)},
		{Index: 1, From: 0, To: 2, Border: style(25400)},
	})
	if err != nil {
		t.Fatalf("AssignGridBorders: %v", err)
	}
	cells := g.ApplyToCells([]CellSpec{{Row: 0, Col: 0, RowSpan: 2, ColSpan: 2, Text: "merged"}})
	if len(cells) != 1 {
		t.Fatalf("cells = %d, want 1", len(cells))
	}
	b := cells[0].Borders
	if b.Left == nil || b.Right == nil || b.Top == nil || b.Bottom == nil {
		t.Fatalf("merged outer borders incomplete: %+v", b)
	}
	// 合并区内部边（宽度 25400）不得被写到锚点上。
	for name, br := range map[string]*BorderSpec{"left": b.Left, "right": b.Right, "top": b.Top, "bottom": b.Bottom} {
		if br.Width != 12700 {
			t.Errorf("%s width = %d, want outer width 12700", name, br.Width)
		}
	}

	p, s := createSlide(t)
	defer p.Close()
	if _, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000, Cells: cells,
	}); err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	raw, ok := PartBytes(p, PartName(s.PartName()))
	if !ok {
		t.Fatal("slide part bytes unavailable")
	}
	if got := strings.Count(string(raw), "<a:ln"); got != 4 {
		t.Fatalf("merged table border line count = %d, want 4 outer sides", got)
	}
}
