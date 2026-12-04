package pptx

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestBatch_AppendsMixedShapesInOrderAndPersists(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	b, err := s.NewBatch()
	if err != nil {
		t.Fatalf("NewBatch: %v", err)
	}
	id1, err := b.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Text: "one"})
	if err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	id2, err := b.AddAutoShape(AutoShapeSpec{X: 100, Y: 0, Width: 1000000, Height: 500000, Geometry: "rect", Text: "two"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	id3, err := b.AddTable(context.Background(), TableSpec{
		X: 0, Y: 600000, Width: 2000000, Height: 1000000,
		Rows: [][]string{{"a", "b"}, {"c", "d"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	if b.Len() != 3 {
		t.Fatalf("Len = %d", b.Len())
	}
	if err := b.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	shapes, err := s.Shapes()
	if err != nil {
		t.Fatalf("Shapes: %v", err)
	}
	if len(shapes) != 3 {
		t.Fatalf("shapes = %d", len(shapes))
	}
	if shapes[0].ID() != id1 || shapes[1].ID() != id2 || shapes[2].ID() != id3 {
		t.Fatalf("ids = %d/%d/%d, want %d/%d/%d", shapes[0].ID(), shapes[1].ID(), shapes[2].ID(), id1, id2, id3)
	}
	if _, ok := shapes[0].(*AutoShape); !ok {
		t.Fatalf("shape 0 = %T", shapes[0])
	}
	if _, ok := shapes[2].(*TableShape); !ok {
		t.Fatalf("shape 2 = %T", shapes[2])
	}
	if err := b.Commit(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("second Commit err = %v", err)
	}
}

func TestBatch_InvalidItemLeavesZeroResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	rev := p.Revision()
	b, err := s.NewBatch()
	if err != nil {
		t.Fatalf("NewBatch: %v", err)
	}
	if _, err := b.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Text: "ok"}); err != nil {
		t.Fatalf("first AddTextBox: %v", err)
	}
	if _, err := b.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 0, Height: 500000}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid add err = %v", err)
	}
	if err := b.Commit(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("Commit err = %v, want ErrInvalidArgument", err)
	}
	if p.Revision() != rev {
		t.Fatalf("revision changed: %d -> %d", rev, p.Revision())
	}
	shapes, err := s.Shapes()
	if err != nil {
		t.Fatalf("Shapes: %v", err)
	}
	if len(shapes) != 0 {
		t.Fatalf("shapes = %d, want 0", len(shapes))
	}
}

func BenchmarkBatchAddTextBox(b *testing.B) {
	for _, n := range []int{1000, 5000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				p, err := New()
				if err != nil {
					b.Fatal(err)
				}
				layouts, err := p.Layouts()
				if err != nil || len(layouts) == 0 {
					p.Close()
					b.Fatalf("Layouts: %v", err)
				}
				s, err := p.AddSlide(layouts[0])
				if err != nil {
					p.Close()
					b.Fatalf("AddSlide: %v", err)
				}
				batch, err := s.NewBatch()
				if err != nil {
					batcherr(b, err)
				}
				for j := 0; j < n; j++ {
					if _, err := batch.AddTextBox(TextBoxSpec{X: int64(j), Y: 0, Width: 100000, Height: 50000, Text: "x"}); err != nil {
						b.Fatal(err)
					}
				}
				if err := batch.Commit(); err != nil {
					b.Fatal(err)
				}
				p.Close()
			}
		})
	}
}

func batcherr(b *testing.B, err error) { b.Helper(); b.Fatal(err) }

func TestBatch_ThousandUniqueIDsAndNames(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	b, err := s.NewBatch()
	if err != nil {
		t.Fatalf("NewBatch: %v", err)
	}
	ids := make(map[ShapeID]bool, 1000)
	for i := 0; i < 1000; i++ {
		id, err := b.AddTextBox(TextBoxSpec{X: int64(i), Y: 0, Width: 10000, Height: 5000, Text: "x"})
		if err != nil {
			t.Fatalf("AddTextBox %d: %v", i, err)
		}
		if ids[id] {
			t.Fatalf("duplicate id %d", id)
		}
		ids[id] = true
	}
	if err := b.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	shapes, err := s.Shapes()
	if err != nil || len(shapes) != 1000 {
		t.Fatalf("shapes = %d, %v", len(shapes), err)
	}
	for _, sh := range shapes {
		if name := sh.Name(); name == "" || strings.Contains(name, "__SHAPE_ID__") {
			t.Fatalf("bad shape name %q", name)
		}
	}
}
