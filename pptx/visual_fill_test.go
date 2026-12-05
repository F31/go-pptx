package pptx

import (
	"errors"
	"strings"
	"testing"
)

func TestSetFill_SolidAndGradientRoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := shape.SetFill(FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "FF0000"}, Alpha: NewOptional(0.5)}); err != nil {
		t.Fatalf("SetFill solid: %v", err)
	}
	raw0, _ := PartBytes(p, PartName(s.PartName()))
	t.Logf("XML after SetFill: %s", raw0)
	fill, _, err := shape.Fill()
	if err != nil || fill.Kind != FillSolid {
		t.Fatalf("Fill = %+v, %v", fill, err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), "solidFill") || !strings.Contains(string(raw), `val="50000"`) {
		t.Fatalf("solid fill XML missing")
	}

	grad := GradientSpec{
		Kind:  "linear",
		Angle: 5400000,
		Stops: []GradientStopSpec{
			{Position: 0, Color: ColorSpec{RGB: "000000"}},
			{Position: 100000, Color: ColorSpec{RGB: "FFFFFF"}, Alpha: NewOptional(0.25)},
		},
	}
	if err := shape.SetFill(FillSpec{Kind: FillGradient, Gradient: &grad}); err != nil {
		t.Fatalf("SetFill gradient: %v", err)
	}
	fill, _, err = shape.Fill()
	if err != nil || fill.Kind != FillGradient || fill.Gradient == nil || len(fill.Gradient.Stops) != 2 {
		t.Fatalf("gradient fill = %+v, %v", fill, err)
	}
}

func TestSetFill_RejectsUnsupportedAndInvalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := shape.SetFill(FillSpec{Kind: FillPattern}); !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("pattern err = %v", err)
	}
	if err := shape.SetFill(FillSpec{Kind: FillGradient, Gradient: &GradientSpec{Stops: []GradientStopSpec{{Position: 0, Color: ColorSpec{RGB: "000000"}}}}}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bad gradient err = %v", err)
	}
}

func TestSetLine_RoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	err = shape.SetLine(LineSpec{
		Width:   25400,
		Fill:    &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "00FF00"}},
		Dash:    "dash",
		Cap:     "rnd",
		Join:    "round",
		HeadEnd: &LineEnd{Type: "triangle", Width: "med", Length: "med"},
		TailEnd: &LineEnd{Type: "arrow", Width: "lg", Length: "lg"},
	})
	if err != nil {
		t.Fatalf("SetLine: %v", err)
	}
	line, _, err := shape.Line()
	if err != nil {
		t.Fatalf("Line: %v", err)
	}
	if !line.Specified || line.Width != 25400 || line.Dash != "dash" || line.Cap != "rnd" || line.Join != "round" {
		t.Fatalf("line = %+v", line)
	}
	if !line.HeadEnd.Specified || line.HeadEnd.Type != "triangle" || !line.TailEnd.Specified || line.TailEnd.Type != "arrow" {
		t.Fatalf("ends = %+v / %+v", line.HeadEnd, line.TailEnd)
	}
}

func TestSetLine_Invalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, _ := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err := shape.SetLine(LineSpec{Width: -1}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("negative width err = %v", err)
	}
	if err := shape.SetLine(LineSpec{Dash: "bogus"}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bad dash err = %v", err)
	}
	if err := shape.SetLine(LineSpec{HeadEnd: &LineEnd{Type: "bogus"}}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bad end err = %v", err)
	}
}

func TestVisualWrite_EdgeBranches(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, _ := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	// Scheme color + path gradient with fillToRect.
	if err := shape.SetFill(FillSpec{Kind: FillSolid, Color: ColorSpec{Scheme: "accent1"}}); err != nil {
		t.Fatalf("scheme fill: %v", err)
	}
	if err := shape.SetFill(FillSpec{Kind: FillGradient, Gradient: &GradientSpec{
		Kind: "path", PathType: "rect", PathLeft: 10000, PathTop: 20000, PathRight: 30000, PathBottom: 40000,
		Stops: []GradientStopSpec{{Position: 0, Color: ColorSpec{Scheme: "accent1"}}, {Position: 100000, Color: ColorSpec{RGB: "FFFFFF"}}},
	}}); err != nil {
		t.Fatalf("path gradient: %v", err)
	}
	// custom dash + miter limit + no-line.
	if err := shape.SetLine(LineSpec{
		Width: 12700, CustomDash: []DashStopSpec{{D: 1, Sp: 2}}, Join: "miter", MiterLimit: 400,
	}); err != nil {
		t.Fatalf("custom dash: %v", err)
	}
	if err := shape.SetLine(LineSpec{NoLine: true}); err != nil {
		t.Fatalf("no line: %v", err)
	}
	// fill insertion path: line exists, no fill.
	p2, s2 := createSlide(t)
	defer p2.Close()
	shape2, _ := s2.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err := shape2.SetLine(LineSpec{Fill: &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "000000"}}}); err != nil {
		t.Fatalf("line first: %v", err)
	}
	if err := shape2.SetFill(FillSpec{Kind: FillNone}); err != nil {
		t.Fatalf("fill after line: %v", err)
	}

	grad := func(kind string, stops ...GradientStopSpec) FillSpec {
		return FillSpec{Kind: FillGradient, Gradient: &GradientSpec{Kind: kind, Stops: stops}}
	}
	badFills := []FillSpec{
		{Kind: FillSolid},
		{Kind: FillSolid, Color: ColorSpec{RGB: "FFFFFF"}, Alpha: NewOptional(2.0)},
		{Kind: FillGradient},
		grad("", GradientStopSpec{Position: 0, Color: ColorSpec{RGB: "000000"}}),
		grad("", GradientStopSpec{Position: 0, Color: ColorSpec{RGB: "000000"}}, GradientStopSpec{Position: 0, Color: ColorSpec{RGB: "FFFFFF"}}),
		grad("", GradientStopSpec{Position: 0, Color: ColorSpec{RGB: "000000"}}, GradientStopSpec{Position: 100000}),
		grad("radial", GradientStopSpec{Position: 0, Color: ColorSpec{RGB: "000000"}}, GradientStopSpec{Position: 100000, Color: ColorSpec{RGB: "FFFFFF"}}),
		{Kind: FillGradient, Gradient: &GradientSpec{Kind: "path", PathType: "bogus", Stops: []GradientStopSpec{{Position: 0, Color: ColorSpec{RGB: "000000"}}, {Position: 100000, Color: ColorSpec{RGB: "FFFFFF"}}}}},
		{Kind: FillGradient, Gradient: &GradientSpec{Kind: "path", PathLeft: 100001, Stops: []GradientStopSpec{{Position: 0, Color: ColorSpec{RGB: "000000"}}, {Position: 100000, Color: ColorSpec{RGB: "FFFFFF"}}}}},
		{Kind: FillUnspecified},
	}
	for _, f := range badFills {
		if err := shape.SetFill(f); err == nil {
			t.Errorf("bad fill accepted: %+v", f)
		}
	}
	badLines := []LineSpec{
		{Dash: "bogus"},
		{Cap: "bogus"},
		{Join: "bogus"},
		{Join: "miter", MiterLimit: -1},
		{CustomDash: []DashStopSpec{{D: -1}}},
	}
	for _, l := range badLines {
		if err := shape.SetLine(l); err == nil {
			t.Errorf("bad line accepted: %+v", l)
		}
	}
	if err := shape.SetLine(LineSpec{HeadEnd: &LineEnd{Width: "bogus"}}); err == nil {
		t.Errorf("bad arrow width accepted")
	}
}
