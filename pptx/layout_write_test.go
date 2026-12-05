package pptx

import (
	"bytes"
	"context"
	"testing"
)

func TestAddLayout_UsableByAddSlideWithPlaceholders(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	m, err := p.Master(0)
	if err != nil {
		t.Fatalf("Master: %v", err)
	}
	layout, err := m.AddLayout(LayoutSpec{
		Name: "Custom Title Body",
		Placeholders: []PlaceholderSpec{
			{Kind: "title", Rect: Rect{X: 914400, Y: 457200, W: 10058400, H: 1141200}},
			{Kind: "obj", Index: 1, Rect: Rect{X: 914400, Y: 1828800, W: 10058400, H: 4114800}},
		},
		Background: &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "F7F7F7"}},
	})
	if err != nil {
		t.Fatalf("AddLayout: %v", err)
	}
	layouts, err := p.Layouts()
	if err != nil || len(layouts) != 5 {
		t.Fatalf("Layouts = %d, %v", len(layouts), err)
	}
	if layouts[4].Name() != "Custom Title Body" {
		t.Fatalf("new layout name = %q", layouts[4].Name())
	}
	s, err := p.AddSlideWithPlaceholders(layout)
	if err != nil {
		t.Fatalf("AddSlideWithPlaceholders: %v", err)
	}
	ph, err := s.Placeholders()
	if err != nil || len(ph) != 2 {
		t.Fatalf("placeholders = %d, %v", len(ph), err)
	}
	ph2, _ := s.Placeholders()
	for _, x := range ph2 {
		if x.Type == "title" {
			box := x.Shape.(*AutoShape)
			tf, _ := box.TextFrame()
			if err := tf.SetPlainText("Custom layout"); err != nil {
				t.Fatalf("set title: %v", err)
			}
		}
	}
	var buf bytes.Buffer
	if _, err := p.Write(context.Background(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	reopened, err := OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	defer reopened.Close()
	layouts2, err := reopened.Layouts()
	if err != nil || len(layouts2) != 5 {
		t.Fatalf("reopened Layouts = %d, %v", len(layouts2), err)
	}
}

func TestRemoveUnusedLayouts(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	m, _ := p.Master(0)
	unused, err := m.AddLayout(LayoutSpec{
		Name:         "Unused",
		Placeholders: []PlaceholderSpec{{Kind: "title", Rect: Rect{X: 0, Y: 0, W: 1000000, H: 500000}}},
	})
	if err != nil {
		t.Fatalf("AddLayout unused: %v", err)
	}
	used, err := m.AddLayout(LayoutSpec{
		Name:         "Used",
		Placeholders: []PlaceholderSpec{{Kind: "title", Rect: Rect{X: 0, Y: 0, W: 1000000, H: 500000}}},
	})
	if err != nil {
		t.Fatalf("AddLayout used: %v", err)
	}
	if _, err := p.AddSlide(used); err != nil {
		t.Fatalf("AddSlide: %v", err)
	}
	n, err := p.RemoveUnusedLayouts()
	if err != nil {
		t.Fatalf("RemoveUnusedLayouts: %v", err)
	}
	if n != 1 {
		t.Fatalf("removed = %d, want 1", n)
	}
	if p.hasPartCurrent(unused.part) {
		t.Fatal("unused layout part still exists")
	}
	if !p.hasPartCurrent(used.part) {
		t.Fatal("used layout removed")
	}
	layouts, _ := p.Layouts()
	if len(layouts) != 5 {
		t.Fatalf("layouts = %d, want 5 (4 standard + used)", len(layouts))
	}
}

func TestLayoutWrite_ErrorBranches(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	m, _ := p.Master(0)
	if _, err := m.AddLayout(LayoutSpec{}); err == nil {
		t.Fatal("empty name should fail")
	}
	if _, err := m.AddLayout(LayoutSpec{Name: "x", Placeholders: []PlaceholderSpec{{Kind: "bogus", Rect: Rect{W: 1, H: 1}}}}); err == nil {
		t.Fatal("bad placeholder kind should fail")
	}
	if _, err := m.AddLayout(LayoutSpec{Name: "x", Placeholders: []PlaceholderSpec{{Kind: "obj", Index: 1, Rect: Rect{W: 1, H: 1}}, {Kind: "obj", Index: 1, Rect: Rect{W: 1, H: 1}}}}); err == nil {
		t.Fatal("duplicate placeholder idx should fail")
	}
	if _, err := m.AddLayout(LayoutSpec{Name: "x", Placeholders: []PlaceholderSpec{{Kind: "obj", Rect: Rect{W: 0, H: 1}}}}); err == nil {
		t.Fatal("zero placeholder rect should fail")
	}
	if _, err := m.AddLayout(LayoutSpec{Name: "x", Background: &FillSpec{Kind: FillNone}}); err == nil {
		t.Fatal("none background should fail")
	}
	var nilMaster *MasterRef
	if _, err := nilMaster.AddLayout(LayoutSpec{Name: "x"}); err == nil {
		t.Fatal("nil master should fail")
	}
}
