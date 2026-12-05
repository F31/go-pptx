package pptx

import (
	"errors"
	"strings"
	"testing"
)

func TestAutoShapeSetGeometry(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{
		X: 0, Y: 0, Width: 1000000, Height: 500000,
		Geometry: "rect", Text: "shape",
	})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := sh.SetGeometry("roundRect"); err != nil {
		t.Fatalf("SetGeometry: %v", err)
	}
	info, _, err := sh.Geometry()
	if err != nil {
		t.Fatalf("Geometry: %v", err)
	}
	if info.Kind != GeometryPreset || info.Preset != "roundRect" {
		t.Fatalf("Geometry = %+v", info)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `<a:prstGeom prst="roundRect">`) {
		t.Errorf("set geometry XML missing: %s", raw)
	}

	custom, err := s.AddCustomShape(CustomShapeSpec{
		X: 0, Y: 0, Width: 1000000, Height: 500000,
		Paths: []GeomPath{{Commands: []PathCommand{
			{Kind: "moveTo", Points: []Point{{X: 0, Y: 0}}},
			{Kind: "lnTo", Points: []Point{{X: 1000000, Y: 500000}}},
			{Kind: "close"},
		}}},
	})
	if err != nil {
		t.Fatalf("AddCustomShape: %v", err)
	}
	if info, _, err := custom.Geometry(); err != nil || info.Kind != GeometryCustom {
		t.Fatalf("custom Geometry = %+v, %v", info, err)
	}
	if err := custom.SetGeometry("ellipse"); err != nil {
		t.Fatalf("SetGeometry(custom): %v", err)
	}
	info, _, err = custom.Geometry()
	if err != nil || info.Kind != GeometryPreset || info.Preset != "ellipse" || len(info.Paths) != 0 {
		t.Fatalf("converted Geometry = %+v, %v", info, err)
	}
}

func TestAutoShapeSetGeometryRejectsInvalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{
		X: 0, Y: 0, Width: 1000000, Height: 500000, Geometry: "rect",
	})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	for _, preset := range []string{"", "bad preset", "<rect>"} {
		if err := sh.SetGeometry(preset); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("SetGeometry(%q) err = %v, want ErrInvalidArgument", preset, err)
		}
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("invalid geometry left residue")
	}
}
