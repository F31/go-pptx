package pptx

import (
	"bytes"
	"errors"
	"testing"
)

func TestAddFreeform_RoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddFreeform(FreeformSpec{
		Points: []Point{{X: 100000, Y: 100000}, {X: 1100000, Y: 100000}, {X: 100000, Y: 700000}},
		Close:  true, Name: "tri", Text: "free",
	})
	if err != nil {
		t.Fatalf("AddFreeform: %v", err)
	}
	box, err := shape.Bounds()
	if err != nil || box.X != 100000 || box.Y != 100000 || box.W != 1000000 || box.H != 600000 {
		t.Fatalf("Bounds = %+v, %v", box, err)
	}
	geom, _, err := shape.Geometry()
	if err != nil || geom.Kind != GeometryCustom || len(geom.Paths) != 1 || len(geom.Paths[0].Commands) != 4 {
		t.Fatalf("Geometry = %+v, %v", geom, err)
	}
	if geom.Paths[0].Commands[0].Points[0] != (Point{X: 0, Y: 0}) || geom.Paths[0].Commands[1].Points[0] != (Point{X: 1000000, Y: 0}) {
		t.Fatalf("translated commands = %+v", geom.Paths[0].Commands)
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
	geom, _, err = shapes[0].(GeometryProvider).Geometry()
	if err != nil || geom.Kind != GeometryCustom {
		t.Fatalf("reopened Geometry = %+v, %v", geom, err)
	}
}

func TestAddFreeform_RejectsDegenerateWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	if _, err := s.AddFreeform(FreeformSpec{Points: []Point{{X: 0, Y: 0}}}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("one point err = %v", err)
	}
	if _, err := s.AddFreeform(FreeformSpec{Points: []Point{{X: 0, Y: 0}, {X: 100, Y: 0}}}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("zero height err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("degenerate freeform left residue")
	}
}

func TestAddFreeform_SmoothOpenAndClosed(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	open, err := s.AddFreeform(FreeformSpec{
		Points: []Point{{X: 0, Y: 0}, {X: 1000000, Y: 500000}, {X: 2000000, Y: 0}},
		Smooth: true,
	})
	if err != nil {
		t.Fatalf("AddFreeform smooth open: %v", err)
	}
	geom, _, err := open.Geometry()
	if err != nil || len(geom.Paths) != 1 || len(geom.Paths[0].Commands) != 3 {
		t.Fatalf("open Geometry = %+v, %v", geom, err)
	}
	if geom.Paths[0].Commands[0].Kind != "moveTo" || geom.Paths[0].Commands[1].Kind != "cubicBezTo" || geom.Paths[0].Commands[2].Kind != "cubicBezTo" {
		t.Fatalf("open commands = %+v", geom.Paths[0].Commands)
	}

	closed, err := s.AddFreeform(FreeformSpec{
		Points: []Point{{X: 0, Y: 0}, {X: 1000000, Y: 500000}, {X: 1000000, Y: 1000000}},
		Smooth: true, Close: true,
	})
	if err != nil {
		t.Fatalf("AddFreeform smooth closed: %v", err)
	}
	geom, _, err = closed.Geometry()
	if err != nil || len(geom.Paths) != 1 || len(geom.Paths[0].Commands) != 5 {
		t.Fatalf("closed Geometry = %+v, %v", geom, err)
	}
	if geom.Paths[0].Commands[4].Kind != "close" {
		t.Fatalf("closed last command = %+v", geom.Paths[0].Commands[4])
	}
}

func TestAddFreeform_Tension(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddFreeform(FreeformSpec{
		Points: []Point{{X: 0, Y: 0}, {X: 1000000, Y: 500000}, {X: 2000000, Y: 0}},
		Smooth: true, Tension: 1,
	})
	if err != nil {
		t.Fatalf("AddFreeform tension: %v", err)
	}
	geom, _, err := shape.Geometry()
	if err != nil || geom.Kind != GeometryCustom {
		t.Fatalf("Geometry = %+v, %v", geom, err)
	}
	cmd := geom.Paths[0].Commands[1]
	if cmd.Points[0] != cmd.Points[2] && cmd.Points[0] != (Point{X: 0, Y: 0}) {
		// Tension=1 时 c1 应等于 p1（首段起点）。
		t.Fatalf("tension=1 first control = %+v", cmd.Points)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	if _, err := s.AddFreeform(FreeformSpec{Points: []Point{{X: 0, Y: 0}, {X: 1, Y: 1}}, Smooth: true, Tension: 2}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("tension err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("invalid tension left residue")
	}
}

func TestAddFreeform_Simplify(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	pts := []Point{{X: 0, Y: 0}, {X: 1000, Y: 100}, {X: 2000, Y: 0}, {X: 3000, Y: 100}, {X: 4000, Y: 0}}
	shape, err := s.AddFreeform(FreeformSpec{Points: pts, SimplifyTolerance: 500})
	if err != nil {
		t.Fatalf("AddFreeform simplify: %v", err)
	}
	geom, _, err := shape.Geometry()
	if err != nil || len(geom.Paths) != 1 {
		t.Fatalf("Geometry = %+v, %v", geom, err)
	}
	cmds := geom.Paths[0].Commands
	if len(cmds) >= len(pts) {
		t.Fatalf("commands = %d, want < %d", len(cmds), len(pts))
	}
	if cmds[0].Points[0] != (Point{X: 0, Y: 0}) || cmds[len(cmds)-1].Points[0] != (Point{X: 4000, Y: 0}) {
		t.Fatalf("endpoints changed: %+v", cmds)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	if _, err := s.AddFreeform(FreeformSpec{Points: pts, SimplifyTolerance: -1}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("negative tolerance err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("invalid tolerance left residue")
	}
}

func TestAddFreeform_LeastSquares(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	pts := []Point{{X: 0, Y: 0}, {X: 1000000, Y: 100000}, {X: 2000000, Y: 300000}, {X: 3000000, Y: 500000}, {X: 4000000, Y: 300000}, {X: 5000000, Y: 100000}, {X: 6000000, Y: 0}}
	shape, err := s.AddFreeform(FreeformSpec{Points: pts, LeastSquares: true})
	if err != nil {
		t.Fatalf("AddFreeform least squares: %v", err)
	}
	geom, _, err := shape.Geometry()
	if err != nil || len(geom.Paths) != 1 {
		t.Fatalf("Geometry = %+v, %v", geom, err)
	}
	cmds := geom.Paths[0].Commands
	if len(cmds) != 3 || cmds[0].Kind != "moveTo" || cmds[1].Kind != "cubicBezTo" || cmds[2].Kind != "cubicBezTo" {
		t.Fatalf("commands = %+v", cmds)
	}
	if cmds[1].Points[2] != (Point{X: 3000000, Y: 500000}) || cmds[2].Points[2] != (Point{X: 6000000, Y: 0}) {
		t.Fatalf("segment endpoints = %+v / %+v", cmds[1].Points[2], cmds[2].Points[2])
	}
}

func TestAddFreeform_LeastSquaresRejectsClose(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	_, err := s.AddFreeform(FreeformSpec{
		Points:       []Point{{X: 0, Y: 0}, {X: 1000000, Y: 100000}, {X: 2000000, Y: 0}, {X: 3000000, Y: 100000}},
		LeastSquares: true, Close: true,
	})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("close err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("rejected least-squares close left residue")
	}
}
