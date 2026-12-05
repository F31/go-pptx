package pptx

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/F31/go-pptx/v2/internal/opc"
)

func TestHyperlink_ExternalAndInternalRoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	layouts, err := p.Layouts()
	if err != nil {
		t.Fatalf("Layouts: %v", err)
	}
	target, err := p.AddSlide(layouts[0])
	if err != nil {
		t.Fatalf("AddSlide: %v", err)
	}
	shape, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := shape.SetLink(LinkSpec{URL: "https://example.com/a?b=1", Tooltip: `say "hi"`}); err != nil {
		t.Fatalf("SetLink external: %v", err)
	}
	got, err := shape.Link()
	if err != nil || got.URL != "https://example.com/a?b=1" || got.Tooltip != `say "hi"` {
		t.Fatalf("Link external = %+v, %v", got, err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), "hlinkClick") {
		t.Fatalf("external link XML missing: %s", raw)
	}
	rels, _, _ := p.relsOf(s.part)
	found := false
	for _, r := range rels {
		if r.Mode == opc.TargetExternal && r.Target == "https://example.com/a?b=1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("external relationship missing")
	}
	if err := shape.SetLink(LinkSpec{URL: "https://example.com/v2", Tooltip: "updated"}); err != nil {
		t.Fatalf("SetLink replace: %v", err)
	}
	got, err = shape.Link()
	if err != nil || got.URL != "https://example.com/v2" || got.Tooltip != "updated" {
		t.Fatalf("replaced Link = %+v, %v", got, err)
	}

	box, err := s.AddTextBox(TextBoxSpec{X: 100, Y: 100, Width: 1000000, Height: 500000, Text: "next"})
	if err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	tf, err := box.TextFrame()
	if err != nil {
		t.Fatalf("TextFrame: %v", err)
	}
	paras, err := tf.Paragraphs()
	if err != nil || len(paras) == 0 {
		t.Fatalf("Paragraphs: %v", err)
	}
	runs, err := paras[0].Runs()
	if err != nil || len(runs) == 0 {
		t.Fatalf("Runs: %v", err)
	}
	if err := runs[0].SetLink(LinkSpec{SlideID: target.ID(), Tooltip: "jump"}); err != nil {
		t.Fatalf("SetLink internal: %v", err)
	}
	got, err = runs[0].Link()
	if err != nil || got.SlideID != target.ID() || got.Tooltip != "jump" {
		t.Fatalf("Link internal = %+v, %v", got, err)
	}
	raw, _ = PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), "ppaction://hlinksldjump") {
		t.Fatalf("internal action missing: %s", raw)
	}
	rels, _, _ = p.relsOf(s.part)
	found = false
	for _, r := range rels {
		if r.Type == opc.RelSlide && strings.HasSuffix(r.Target, "slide2.xml") {
			found = true
		}
	}
	if !found {
		t.Fatalf("internal slide relationship missing")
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
	if err != nil {
		t.Fatalf("Shapes: %v", err)
	}
	found = false
	for _, sh := range shapes {
		a, ok := sh.(*AutoShape)
		if !ok {
			continue
		}
		l, err := a.Link()
		if err == nil && l.URL == "https://example.com/v2" && l.Tooltip == "updated" {
			found = true
		}
	}
	if !found {
		t.Fatalf("reopened shape link missing")
	}
}

func TestHyperlink_RejectsUnsafeWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	if err := shape.SetLink(LinkSpec{URL: "javascript:alert(1)"}); !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("javascript err = %v", err)
	}
	if err := shape.SetLink(LinkSpec{URL: "https://x", SlideID: 1}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("both targets err = %v", err)
	}
	if err := shape.SetLink(LinkSpec{SlideID: 99999}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing slide err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("rejected link left residue")
	}
}

func TestAddCustomShape_RoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddCustomShape(CustomShapeSpec{
		X: 100, Y: 200, Width: 1000000, Height: 500000,
		Paths: []GeomPath{{Commands: []PathCommand{
			{Kind: "moveTo", Points: []Point{{X: 0, Y: 0}}},
			{Kind: "lnTo", Points: []Point{{X: 1000000, Y: 0}}},
			{Kind: "cubicBezTo", Points: []Point{{X: 1000000, Y: 0}, {X: 1000000, Y: 500000}, {X: 0, Y: 500000}}},
			{Kind: "quadBezTo", Points: []Point{{X: 0, Y: 250000}, {X: 0, Y: 0}}},
			{Kind: "close"},
		}}},
	})
	if err != nil {
		t.Fatalf("AddCustomShape: %v", err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), "custGeom") || !strings.Contains(string(raw), "cubicBezTo") {
		t.Fatalf("custGeom XML missing: %s", raw)
	}
	geom, _, err := shape.Geometry()
	if err != nil || geom.Kind != GeometryCustom || len(geom.Paths) != 1 || len(geom.Paths[0].Commands) != 5 {
		t.Fatalf("Geometry = %+v, %v", geom, err)
	}
}

func TestAddCustomShape_RejectsInvalidWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	_, err := s.AddCustomShape(CustomShapeSpec{X: 0, Y: 0, Width: 100, Height: 100, Paths: []GeomPath{{Commands: []PathCommand{
		{Kind: "cubicBezTo", Points: []Point{{X: 0, Y: 0}, {X: 1, Y: 1}}},
	}}}})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bad points err = %v", err)
	}
	_, err = s.AddCustomShape(CustomShapeSpec{X: 0, Y: 0, Width: 100, Height: 100, Paths: []GeomPath{{Commands: []PathCommand{
		{Kind: "nope", Points: []Point{{X: 0, Y: 0}}},
	}}}})
	if !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("unknown cmd err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("rejected custom shape left residue")
	}
}

func TestAddCustomShape_ArcAndGuides(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	shape, err := s.AddCustomShape(CustomShapeSpec{
		X: 0, Y: 0, Width: 1000000, Height: 1000000,
		Guides: []GeomGuide{{Name: "g1", Fmla: "val 50000"}, {Name: "g2", Fmla: "*/ g1 2"}},
		Paths: []GeomPath{{Commands: []PathCommand{
			{Kind: "moveTo", Points: []Point{{X: 0, Y: 0}}},
			{Kind: "arcTo", Points: []Point{{X: 500000, Y: 500000}}, WR: 500000, HR: 500000, StartAngle: 0, SwingAngle: 5400000},
			{Kind: "close"},
		}}},
	})
	if err != nil {
		t.Fatalf("AddCustomShape arc: %v", err)
	}
	geom, _, err := shape.Geometry()
	if err != nil || geom.Kind != GeometryCustom || len(geom.Guides) != 2 || len(geom.Paths) != 1 {
		t.Fatalf("Geometry = %+v, %v", geom, err)
	}
	arc := geom.Paths[0].Commands[1]
	if arc.Kind != "arcTo" || arc.WR != 500000 || arc.HR != 500000 || arc.SwingAngle != 5400000 {
		t.Fatalf("arc = %+v", arc)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), "a:arcTo") || !strings.Contains(string(raw), `name="g2"`) {
		t.Fatalf("arc/guide XML missing: %s", raw)
	}
}
