package pptx

import (
	"bytes"
	"errors"
	"testing"
)

func TestAddGroup_UngroupRoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	a1, err := s.AddAutoShape(AutoShapeSpec{X: 100000, Y: 200000, Width: 1000000, Height: 500000, Geometry: "rect", Text: "one"})
	if err != nil {
		t.Fatalf("AddAutoShape 1: %v", err)
	}
	a2, err := s.AddAutoShape(AutoShapeSpec{X: 1500000, Y: 900000, Width: 800000, Height: 600000, Geometry: "ellipse", Text: "two"})
	if err != nil {
		t.Fatalf("AddAutoShape 2: %v", err)
	}
	id1, id2 := a1.ID(), a2.ID()
	group, err := s.AddGroup(GroupSpec{ShapeIDs: []ShapeID{id2, id1}, Name: "Pair", AltText: "grouped"})
	if err != nil {
		t.Fatalf("AddGroup: %v", err)
	}
	if group.Kind() != ShapeGroup {
		t.Fatalf("kind = %v", group.Kind())
	}
	children, err := group.Children()
	if err != nil || len(children) != 2 {
		t.Fatalf("Children = %d, %v", len(children), err)
	}
	if children[0].ID() != id1 || children[1].ID() != id2 {
		t.Fatalf("z-order = %d,%d want %d,%d", children[0].ID(), children[1].ID(), id1, id2)
	}
	box, err := group.Bounds()
	if err != nil || box.X != 100000 || box.Y != 200000 || box.W != 2200000 || box.H != 1300000 {
		t.Fatalf("Bounds = %+v, %v", box, err)
	}
	shapes, err := s.Shapes()
	if err != nil || len(shapes) != 1 {
		t.Fatalf("top shapes = %d, %v", len(shapes), err)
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
	shapes, err = s2.Shapes()
	if err != nil || len(shapes) != 1 {
		t.Fatalf("reopened shapes = %d, %v", len(shapes), err)
	}
	g2, ok := shapes[0].(*GroupShape)
	if !ok {
		t.Fatalf("reopened shape = %T", shapes[0])
	}
	children, err = g2.Children()
	if err != nil || len(children) != 2 || children[0].ID() != id1 {
		t.Fatalf("reopened children = %+v, %v", children, err)
	}
	if err := g2.Ungroup(); err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	shapes, err = s2.Shapes()
	if err != nil || len(shapes) != 2 {
		t.Fatalf("after ungroup shapes = %d, %v", len(shapes), err)
	}
	if shapes[0].ID() != id1 || shapes[1].ID() != id2 {
		t.Fatalf("after ungroup order = %d,%d", shapes[0].ID(), shapes[1].ID())
	}
}

func TestAddGroup_RejectsInvalidWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	a1, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	if _, err := s.AddGroup(GroupSpec{ShapeIDs: []ShapeID{a1.ID(), a1.ID()}}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("duplicate err = %v", err)
	}
	if _, err := s.AddGroup(GroupSpec{ShapeIDs: []ShapeID{a1.ID(), 99999}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v", err)
	}
	if _, err := s.AddGroup(GroupSpec{}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("empty err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("rejected group left residue")
	}
}
