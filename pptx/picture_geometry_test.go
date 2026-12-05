package pptx

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestPictureSetCropGeometry_RoundTripAndReset(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	pic, err := s.AddPicture(context.Background(), BytesMedia(testPNG(40, 30, 120), "image/png"), PictureSpec{
		X: 100000, Y: 200000, Width: 2000000, Height: 1500000, Fit: FitStretch,
	})
	if err != nil {
		t.Fatalf("AddPicture: %v", err)
	}
	paths := []GeomPath{{Commands: []PathCommand{
		{Kind: "moveTo", Points: []Point{{X: 0, Y: 0}}},
		{Kind: "lnTo", Points: []Point{{X: 2000000, Y: 0}}},
		{Kind: "lnTo", Points: []Point{{X: 0, Y: 1500000}}},
		{Kind: "close"},
	}}}
	if err := pic.SetCropGeometry(paths); err != nil {
		t.Fatalf("SetCropGeometry: %v", err)
	}
	geom, _, err := pic.Geometry()
	if err != nil || geom.Kind != GeometryCustom || len(geom.Paths) != 1 || len(geom.Paths[0].Commands) != 4 {
		t.Fatalf("Geometry = %+v, %v", geom, err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), "<p:pic>") || !strings.Contains(string(raw), "custGeom") || !strings.Contains(string(raw), "blipFill") {
		t.Fatalf("picture geometry XML missing: %s", raw)
	}

	var buf bytes.Buffer
	if _, err := p.Write(t.Context(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	reopened, err := OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	defer reopened.Close()
	s2, err := reopened.Slide(0)
	if err != nil {
		t.Fatalf("Slide: %v", err)
	}
	shapes, err := s2.Shapes()
	if err != nil || len(shapes) != 1 {
		t.Fatalf("Shapes = %d, %v", len(shapes), err)
	}
	pic2, ok := shapes[0].(*PictureShape)
	if !ok {
		t.Fatalf("shape = %T", shapes[0])
	}
	geom, _, err = pic2.Geometry()
	if err != nil || geom.Kind != GeometryCustom {
		t.Fatalf("reopened Geometry = %+v, %v", geom, err)
	}
	if err := pic2.SetCropGeometry(nil); err != nil {
		t.Fatalf("reset: %v", err)
	}
	geom, _, err = pic2.Geometry()
	if err != nil || geom.Kind != GeometryPreset || geom.Preset != "rect" {
		t.Fatalf("reset Geometry = %+v, %v", geom, err)
	}
}

func TestPictureSetCropGeometry_RejectsInvalidWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	pic, err := s.AddPicture(context.Background(), BytesMedia(testPNG(20, 20, 80), "image/png"), PictureSpec{
		X: 0, Y: 0, Width: 1000000, Height: 1000000, Fit: FitStretch,
	})
	if err != nil {
		t.Fatalf("AddPicture: %v", err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	err = pic.SetCropGeometry([]GeomPath{{Commands: []PathCommand{
		{Kind: "cubicBezTo", Points: []Point{{X: 0, Y: 0}, {X: 1, Y: 1}}},
	}}})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bad path err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("rejected picture geometry left residue")
	}
}
