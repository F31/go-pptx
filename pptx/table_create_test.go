package pptx

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

// tableWriteReopen 把 p 写出为字节，再从字节重开并返回 Presentation。
func tableWriteReopen(t *testing.T, p *Presentation) *Presentation {
	t.Helper()
	var buf bytes.Buffer
	if _, err := p.Write(context.Background(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	reopened, err := OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	return reopened
}

// cellText 返回单元格 TextFrame 的纯文本（段落以 '\n' 连接）。
func cellText(t *testing.T, cell *Cell) string {
	t.Helper()
	tf, err := cell.TextFrame()
	if err != nil {
		t.Fatalf("TextFrame: %v", err)
	}
	paras, err := tf.Paragraphs()
	if err != nil {
		t.Fatalf("Paragraphs: %v", err)
	}
	parts := make([]string, 0, len(paras))
	for _, para := range paras {
		txt, err := para.Text()
		if err != nil {
			t.Fatalf("Paragraph.Text: %v", err)
		}
		parts = append(parts, txt)
	}
	return strings.Join(parts, "\n")
}

// tableFromSlide 返回页面中第一个表格句柄。
func tableFromSlide(t *testing.T, s *Slide) *TableShape {
	t.Helper()
	shapes, err := s.Shapes()
	if err != nil {
		t.Fatalf("Shapes: %v", err)
	}
	for _, sh := range shapes {
		if tb, ok := sh.(*TableShape); ok {
			return tb
		}
	}
	t.Fatal("no table shape on slide")
	return nil
}

// TestAddTable_RoundTrip 验证 AddTable 创建 → 读回 → 写盘 → 重开的完整往返：
// 行列数、单元格文本、样式开关在重开后依然一致。
func TestAddTable_RoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 914400, Y: 914400, Width: 4000000, Height: 2000000,
		Name:     "对比表",
		FirstRow: true,
		BandRow:  true,
		Rows: [][]string{
			{"型号", "容量", "价格"},
			{"A100", "80GB", "10000"},
			{"H800", "128GB", "15000"},
		},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	if tb == nil {
		t.Fatal("AddTable returned nil handle")
	}
	if tb.Kind() != ShapeTable {
		t.Fatalf("Kind = %v, want ShapeTable", tb.Kind())
	}
	rows, err := tb.RowCount()
	if err != nil {
		t.Fatalf("RowCount: %v", err)
	}
	cols, err := tb.ColumnCount()
	if err != nil {
		t.Fatalf("ColumnCount: %v", err)
	}
	if rows != 3 || cols != 3 {
		t.Fatalf("dims = %dx%d, want 3x3", rows, cols)
	}
	cell, err := tb.Cell(1, 2)
	if err != nil {
		t.Fatalf("Cell(1,2): %v", err)
	}
	if got := cellText(t, cell); !strings.Contains(got, "10000") {
		t.Fatalf("cell(1,2) text = %q, want contains 10000", got)
	}
	flags, err := tb.StyleFlags()
	if err != nil {
		t.Fatalf("StyleFlags: %v", err)
	}
	if flags.FirstRow != ToggleOn || flags.BandRow != ToggleOn {
		t.Fatalf("style flags = %+v, want FirstRow+BandRow = on", flags)
	}

	// 写盘重开：表格数据必须保留。
	reopened := tableWriteReopen(t, p)
	defer reopened.Close()
	s2, err := reopened.Slide(0)
	if err != nil {
		t.Fatalf("Slide(0): %v", err)
	}
	tb2 := tableFromSlide(t, s2)
	rows2, err := tb2.RowCount()
	if err != nil {
		t.Fatalf("RowCount after reopen: %v", err)
	}
	cols2, err := tb2.ColumnCount()
	if err != nil {
		t.Fatalf("ColumnCount after reopen: %v", err)
	}
	if rows2 != 3 || cols2 != 3 {
		t.Fatalf("dims after reopen = %dx%d", rows2, cols2)
	}
	cell2, err := tb2.Cell(2, 1)
	if err != nil {
		t.Fatalf("Cell(2,1) after reopen: %v", err)
	}
	if got := cellText(t, cell2); !strings.Contains(got, "128GB") {
		t.Fatalf("cell(2,1) after reopen = %q, want 128GB", got)
	}
	flags2, err := tb2.StyleFlags()
	if err != nil {
		t.Fatalf("StyleFlags after reopen: %v", err)
	}
	if flags2.FirstRow != ToggleOn || flags2.BandRow != ToggleOn {
		t.Fatalf("style flags after reopen = %+v", flags2)
	}
}

// TestAddTable_MultiLineCells 验证单元格内 '\n' 拆成多段（与 TextBox 语义一致）。
func TestAddTable_MultiLineCells(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Rows: [][]string{{"第一行\n第二行"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	cell, err := tb.Cell(0, 0)
	if err != nil {
		t.Fatalf("Cell: %v", err)
	}
	tf, err := cell.TextFrame()
	if err != nil {
		t.Fatalf("TextFrame: %v", err)
	}
	paras, err := tf.Paragraphs()
	if err != nil {
		t.Fatalf("Paragraphs: %v", err)
	}
	if len(paras) != 2 {
		t.Fatalf("paragraph count = %d, want 2", len(paras))
	}
	if got := cellText(t, cell); got != "第一行\n第二行" {
		t.Fatalf("cell text = %q", got)
	}
}

// TestAddTable_ValidationErrors 验证非法规格全部拒绝。
func TestAddTable_ValidationErrors(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	cases := []struct {
		name string
		spec TableSpec
	}{
		{"零尺寸", TableSpec{X: 0, Y: 0, Width: 0, Height: 100, Rows: [][]string{{"a"}}}},
		{"无行", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Rows: nil}},
		{"无列", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Rows: [][]string{{}}}},
		{"参差行", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Rows: [][]string{{"a", "b"}, {"c"}}}},
		{"列宽数不匹配", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Rows: [][]string{{"a", "b"}}, ColWidths: []int64{1}}},
		{"行高数不匹配", TableSpec{X: 0, Y: 0, Width: 100, Height: 100, Rows: [][]string{{"a"}, {"b"}}, RowHeights: []int64{1}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.AddTable(context.Background(), tc.spec); !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("AddTable(%s) = %v, want ErrInvalidArgument", tc.name, err)
			}
		})
	}
}

// TestAddTable_ZOrderAndShapes 验证新表格追加在 spTree 末尾（z-order 最上层）。
func TestAddTable_ZOrderAndShapes(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	if _, err := s.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 100, Height: 100, Text: "box"}); err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	if _, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Rows: [][]string{{"a", "b"}, {"c", "d"}},
	}); err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	shapes, err := s.Shapes()
	if err != nil {
		t.Fatalf("Shapes: %v", err)
	}
	if len(shapes) != 2 {
		t.Fatalf("shape count = %d, want 2", len(shapes))
	}
	if _, ok := shapes[1].(*TableShape); !ok {
		t.Fatalf("last shape is not table: %T", shapes[1])
	}
}
