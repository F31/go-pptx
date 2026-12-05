package pptx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestSlideSetShapesFillAndLine(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	box, err := s.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Text: "one"})
	if err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	sh1, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 600000, Width: 1000000, Height: 500000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	sh2, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 1200000, Width: 1000000, Height: 500000, Geometry: "ellipse"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	ids := []ShapeID{box.ID(), sh1.ID(), sh2.ID(), sh2.ID()}
	fill := FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "00ff00"}}
	rev := p.Revision()
	if err := s.SetShapesFill(ids, fill); err != nil {
		t.Fatalf("SetShapesFill: %v", err)
	}
	if p.Revision() != rev+1 {
		t.Fatalf("revision = %d, want %d (single transaction)", p.Revision(), rev+1)
	}
	for _, sh := range []*AutoShape{box, sh1, sh2} {
		info, _, err := sh.Fill()
		if err != nil {
			t.Fatalf("Fill: %v", err)
		}
		if info.Kind != FillSolid || info.Color.RGB != "00FF00" {
			t.Fatalf("shape %d fill = %+v", sh.ID(), info)
		}
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if n := strings.Count(string(raw), `<a:solidFill><a:srgbClr val="00FF00"/></a:solidFill>`); n != 3 {
		t.Fatalf("solidFill count = %d, want 3 (duplicate id applied twice?)", n)
	}

	line := LineSpec{Width: 12700, Fill: &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "ff0000"}}, Dash: "dash"}
	rev = p.Revision()
	if err := s.SetShapesLine(ids, line); err != nil {
		t.Fatalf("SetShapesLine: %v", err)
	}
	if p.Revision() != rev+1 {
		t.Fatalf("line revision = %d, want %d", p.Revision(), rev+1)
	}
	for _, sh := range []*AutoShape{box, sh1, sh2} {
		style, _, err := sh.Line()
		if err != nil {
			t.Fatalf("Line: %v", err)
		}
		if !style.Specified || style.Width != 12700 || style.Dash != "dash" || style.Color.RGB != "FF0000" {
			t.Fatalf("shape %d line = %+v", sh.ID(), style)
		}
	}
}

func TestSlideSetShapesStyleErrorsLeaveNoResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	table, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 600000, Width: 1000000, Height: 500000,
		Rows: [][]string{{"A"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	fill := FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "00ff00"}}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()

	if err := s.SetShapesFill([]ShapeID{sh.ID(), 999999}, fill); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing id err = %v, want ErrNotFound", err)
	}
	if err := s.SetShapesFill([]ShapeID{sh.ID(), table.ID()}, fill); !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("table target err = %v, want ErrUnsupportedEdit", err)
	}
	if err := s.SetShapesFill([]ShapeID{sh.ID()}, FillSpec{Kind: FillSolid}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid spec err = %v, want ErrInvalidArgument", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("failed batch left residue")
	}
	if info, _, err := sh.Fill(); err != nil || info.Kind != FillUnspecified {
		t.Fatalf("fill after failed batch = %+v, %v", info, err)
	}

	if err := s.SetShapesFill(nil, fill); err != nil {
		t.Fatalf("empty batch: %v", err)
	}
	if p.Revision() != rev {
		t.Fatal("empty batch changed revision")
	}
}
