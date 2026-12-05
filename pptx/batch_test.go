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

func TestBatch_PictureAndChartAtomic(t *testing.T) {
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
	id2, err := b.AddPicture(context.Background(), BytesMedia(testPNG(10, 5, 0), "image/png"), PictureSpec{
		X: 0, Y: 600000, Width: 200000, Height: 100000, Fit: FitStretch,
	})
	if err != nil {
		t.Fatalf("AddPicture: %v", err)
	}
	id3, err := b.AddChart(context.Background(), chartSpecFixture())
	if err != nil {
		t.Fatalf("AddChart: %v", err)
	}
	if err := b.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	shapes, err := s.Shapes()
	if err != nil || len(shapes) != 3 {
		t.Fatalf("shapes = %d, %v", len(shapes), err)
	}
	if shapes[0].ID() != id1 || shapes[1].ID() != id2 || shapes[2].ID() != id3 {
		t.Fatalf("ids = %d/%d/%d", shapes[0].ID(), shapes[1].ID(), shapes[2].ID())
	}
	if shapes[1].Kind() != ShapePicture || shapes[2].Kind() != ShapeChart {
		t.Fatalf("kinds = %s/%s", shapes[1].Kind(), shapes[2].Kind())
	}
	if n := len(mediaParts(p)); n != 1 {
		t.Fatalf("media parts = %d", n)
	}
	rels, _, _ := p.relsOf(s.part)
	seenImage, seenChart := false, false
	for _, r := range rels {
		if r.Type == relImage {
			seenImage = true
		}
		if r.Type == relChart {
			seenChart = true
		}
	}
	if !seenImage || !seenChart {
		t.Fatalf("slide rels missing image/chart")
	}
}

func TestBatch_InvalidPictureOrChartLeavesNoResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	rev := p.Revision()
	b, _ := s.NewBatch()
	if _, err := b.AddPicture(context.Background(), BytesMedia([]byte("junk"), ""), PictureSpec{}); !errors.Is(err, ErrUnsupportedFormat) {
		// junk is actually unsupported format; AddPicture reads before spec check.
		t.Fatalf("bad picture err = %v", err)
	}
	if err := b.Commit(); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("Commit err = %v", err)
	}
	if p.Revision() != rev || len(mediaParts(p)) != 0 {
		t.Fatalf("revision/media changed: %d, %v", p.Revision(), mediaParts(p))
	}

	b2, _ := s.NewBatch()
	if _, err := b2.AddChart(context.Background(), ChartSpec{Type: ChartBar, Width: 100000, Height: 100000}); err == nil {
		t.Fatal("empty chart should fail")
	}
	if err := b2.Commit(); err == nil {
		t.Fatal("Commit should preserve Add error")
	}
	if p.hasPartCurrent("/ppt/charts/chart1.xml") {
		t.Fatal("chart part residue")
	}
}

func BenchmarkBatchAddPictureChart(b *testing.B) {
	png := testPNG(16, 16, 0)
	for i := 0; i < b.N; i++ {
		p, err := New()
		if err != nil {
			b.Fatal(err)
		}
		layouts, _ := p.Layouts()
		s, err := p.AddSlide(layouts[0])
		if err != nil {
			b.Fatal(err)
		}
		batch, err := s.NewBatch()
		if err != nil {
			b.Fatal(err)
		}
		if _, err := batch.AddPicture(context.Background(), BytesMedia(png, "image/png"), PictureSpec{X: 0, Y: 0, Width: 100000, Height: 100000, Fit: FitStretch}); err != nil {
			b.Fatal(err)
		}
		if _, err := batch.AddChart(context.Background(), chartSpecFixture()); err != nil {
			b.Fatal(err)
		}
		if err := batch.Commit(); err != nil {
			b.Fatal(err)
		}
		p.Close()
	}
}
