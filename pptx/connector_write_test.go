package pptx

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestAddConnector_RoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	conn, err := s.AddConnector(ConnectorSpec{
		X: 100000, Y: 200000, Width: 2000000, Height: 800000,
		Geometry: "bentConnector3", Name: "flow",
		Line: &LineSpec{
			Width:   25400,
			Fill:    &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "0070C0"}},
			Dash:    "dash",
			TailEnd: &LineEnd{Type: "triangle", Width: "med", Length: "med"},
		},
	})
	if err != nil {
		t.Fatalf("AddConnector: %v", err)
	}
	if conn.Kind() != ShapeConnector || conn.Name() != "flow" {
		t.Fatalf("connector kind/name = %v/%q", conn.Kind(), conn.Name())
	}
	box, err := conn.Bounds()
	if err != nil || box.W != 2000000 || box.H != 800000 {
		t.Fatalf("Bounds = %+v, %v", box, err)
	}
	line, _, err := conn.Line()
	if err != nil || !line.Specified || line.Width != 25400 || line.Dash != "dash" || !line.TailEnd.Specified {
		t.Fatalf("Line = %+v, %v", line, err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), "<p:cxnSp>") || !strings.Contains(string(raw), `prst="bentConnector3"`) {
		t.Fatalf("connector XML missing: %s", raw)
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
	conn2, ok := shapes[0].(*OpaqueShape)
	if !ok || conn2.Kind() != ShapeConnector {
		t.Fatalf("reopened = %T %v", shapes[0], shapes[0].Kind())
	}
	line, _, err = conn2.Line()
	if err != nil || line.Width != 25400 || line.Dash != "dash" {
		t.Fatalf("reopened Line = %+v, %v", line, err)
	}
}

func TestAddConnector_DefaultLineAndRejectsInvalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	conn, err := s.AddConnector(ConnectorSpec{X: 0, Y: 0, Width: 1000000})
	if err != nil {
		t.Fatalf("AddConnector default: %v", err)
	}
	line, _, err := conn.Line()
	if err != nil || !line.Specified || line.Width != 12700 {
		t.Fatalf("default Line = %+v, %v", line, err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	if _, err := s.AddConnector(ConnectorSpec{X: 0, Y: 0, Width: 0, Height: 0}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("zero err = %v", err)
	}
	if _, err := s.AddConnector(ConnectorSpec{X: 0, Y: 0, Width: 1, Height: 1, Geometry: "nope"}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("geometry err = %v", err)
	}
	if _, err := s.AddConnector(ConnectorSpec{X: 0, Y: 0, Width: 1, Height: 1, Line: &LineSpec{Width: -1}}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("line err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("rejected connector left residue")
	}
}

func TestAddConnector_EndpointBinding(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	a, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 1: %v", err)
	}
	b, err := s.AddAutoShape(AutoShapeSpec{X: 3000000, Y: 1000000, Width: 1000000, Height: 500000, Geometry: "ellipse"})
	if err != nil {
		t.Fatalf("AddAutoShape 2: %v", err)
	}
	id1, id2 := a.ID(), b.ID()
	conn, err := s.AddConnector(ConnectorSpec{
		X: 1000000, Y: 250000, Width: 2000000, Height: 750000, Geometry: "straightConnector1",
		StartShapeID: id1, StartSite: 0, EndShapeID: id2, EndSite: 2,
	})
	if err != nil {
		t.Fatalf("AddConnector bound: %v", err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `a:stCxn id="`+strconv.FormatInt(int64(id1), 10)+`" idx="0"`) ||
		!strings.Contains(string(raw), `a:endCxn id="`+strconv.FormatInt(int64(id2), 10)+`" idx="2"`) {
		t.Fatalf("binding XML missing: %s", raw)
	}
	if conn.Kind() != ShapeConnector {
		t.Fatalf("kind = %v", conn.Kind())
	}
}

func TestAddConnector_BindingRejectsMissingWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	_, err := s.AddConnector(ConnectorSpec{X: 0, Y: 0, Width: 1000000, StartShapeID: 99999})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing target err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("rejected binding left residue")
	}
}

func TestAddConnector_AutoRoute(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	a, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 1: %v", err)
	}
	b, err := s.AddAutoShape(AutoShapeSpec{X: 3000000, Y: 0, Width: 1000000, Height: 1000000, Geometry: "ellipse"})
	if err != nil {
		t.Fatalf("AddAutoShape 2: %v", err)
	}
	if _, err := s.AddConnector(ConnectorSpec{
		AutoRoute: true, StartShapeID: a.ID(), EndShapeID: b.ID(), Geometry: "straightConnector1",
	}); err != nil {
		t.Fatalf("AutoRoute: %v", err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `<a:off x="1000000" y="500000"/>`) ||
		!strings.Contains(string(raw), `<a:ext cx="2000000" cy="0"/>`) {
		t.Fatalf("routed xfrm missing: %s", raw)
	}
	if _, err := s.AddConnector(ConnectorSpec{
		AutoRoute: true, StartShapeID: b.ID(), EndShapeID: a.ID(), Geometry: "straightConnector1",
	}); err != nil {
		t.Fatalf("AutoRoute reverse: %v", err)
	}
	raw, _ = PartBytes(p, PartName(s.PartName()))
	if strings.Count(string(raw), `flipH="1"`) != 1 || strings.Contains(string(raw), `flipV="1"`) {
		t.Fatalf("reverse flip missing/wrong: %s", raw)
	}

	before, _ := PartBytes(p, PartName(s.PartName()))
	if _, err := s.AddConnector(ConnectorSpec{AutoRoute: true, StartShapeID: a.ID()}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("missing end err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) {
		t.Fatal("rejected AutoRoute left residue")
	}
}

func TestSetShapePosition_ReroutesConnector(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	a, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 1: %v", err)
	}
	b, err := s.AddAutoShape(AutoShapeSpec{X: 3000000, Y: 1000000, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 2: %v", err)
	}
	conn, err := s.AddConnector(ConnectorSpec{
		AutoRoute: true, StartShapeID: a.ID(), EndShapeID: b.ID(), Geometry: "straightConnector1",
	})
	if err != nil {
		t.Fatalf("AddConnector: %v", err)
	}
	before, err := conn.Bounds()
	if err != nil {
		t.Fatalf("connector bounds before: %v", err)
	}
	if err := s.SetShapePosition(b.ID(), 3000000, 2000000); err != nil {
		t.Fatalf("SetShapePosition: %v", err)
	}
	box, err := b.Bounds()
	if err != nil || box.X != 3000000 || box.Y != 2000000 {
		t.Fatalf("moved bounds = %+v, %v", box, err)
	}
	after, err := conn.Bounds()
	if err != nil {
		t.Fatalf("connector bounds after: %v", err)
	}
	if before == after {
		t.Fatalf("connector did not reroute: before=%+v after=%+v", before, after)
	}
	rev := p.Revision()
	if err := s.SetShapePosition(9999, 0, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing shape err = %v", err)
	}
	if p.Revision() != rev {
		t.Fatal("missing shape changed revision")
	}
}

func TestAddConnector_UseSites(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	a, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 1: %v", err)
	}
	b, err := s.AddAutoShape(AutoShapeSpec{X: 3000000, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 2: %v", err)
	}
	if _, err := s.AddConnector(ConnectorSpec{
		AutoRoute: true, UseSites: true, StartShapeID: a.ID(), StartSite: 0, EndShapeID: b.ID(), EndSite: 0,
		Geometry: "straightConnector1",
	}); err != nil {
		t.Fatalf("AddConnector: %v", err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `<a:off x="500000" y="0"/>`) ||
		!strings.Contains(string(raw), `<a:ext cx="3000000" cy="0"/>`) {
		t.Fatalf("site-routed xfrm missing: %s", raw)
	}
}

func TestAddConnector_UseSitesRequiresAutoRoute(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	before, _ := PartBytes(p, PartName(s.PartName()))
	if _, err := s.AddConnector(ConnectorSpec{X: 0, Y: 0, Width: 100, UseSites: true}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) {
		t.Fatal("invalid connector flags left residue")
	}
}

func TestPresetSitePoint(t *testing.T) {
	r := Rect{X: 0, Y: 0, W: 1000000, H: 500000}
	for site, want := range map[uint32]Point{
		0: {X: 500000, Y: 0}, 1: {X: 0, Y: 250000},
		2: {X: 500000, Y: 500000}, 3: {X: 1000000, Y: 250000},
	} {
		got, ok := presetSitePoint("rect", r, site)
		if !ok || got != want {
			t.Errorf("rect site %d = %+v, %v; want %+v", site, got, ok, want)
		}
		if got, ok := presetSitePoint("roundRect", r, site); !ok || got != want {
			t.Errorf("roundRect site %d = %+v, %v; want %+v", site, got, ok, want)
		}
	}
	if got, ok := presetSitePoint("ellipse", r, 2); !ok || got != (Point{X: 0, Y: 250000}) {
		t.Errorf("ellipse site 2 = %+v, %v", got, ok)
	}
	if _, ok := presetSitePoint("ellipse", Rect{X: 0, Y: 0, W: 1000000, H: 500000}, 8); ok {
		t.Error("ellipse site 8 should be out of range")
	}
	if _, ok := presetSitePoint("diamond", r, 0); ok {
		t.Error("unknown preset should fall back")
	}
}

func TestSetShapePosition_ReroutesSiteConnector(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	a, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 1: %v", err)
	}
	b, err := s.AddAutoShape(AutoShapeSpec{X: 3000000, Y: 0, Width: 1000000, Height: 1000000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape 2: %v", err)
	}
	conn, err := s.AddConnector(ConnectorSpec{
		AutoRoute: true, UseSites: true, StartShapeID: a.ID(), StartSite: 0, EndShapeID: b.ID(), EndSite: 1,
		Geometry: "straightConnector1",
	})
	if err != nil {
		t.Fatalf("AddConnector: %v", err)
	}
	if err := s.SetShapePosition(b.ID(), 3000000, 2000000); err != nil {
		t.Fatalf("SetShapePosition: %v", err)
	}
	doc, tree, err := s.slideTree()
	if err != nil {
		t.Fatalf("slideTree: %v", err)
	}
	want, err := connectorRoute(doc, tree, a.ID(), b.ID(), connectorRouteOpts{startSite: 0, endSite: 1, useSites: true})
	if err != nil {
		t.Fatalf("connectorRoute: %v", err)
	}
	box, err := conn.Bounds()
	if err != nil {
		t.Fatalf("Bounds: %v", err)
	}
	if box.X != EMU(want.X) || box.Y != EMU(want.Y) || box.W != EMU(want.W) || box.H != EMU(want.H) {
		t.Fatalf("site reroute = %+v, want %+v", box, want)
	}
}
