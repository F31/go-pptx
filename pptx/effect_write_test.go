package pptx

import (
	"errors"
	"strings"
	"testing"
)

func TestSetShadow_AddPreserveClear(t *testing.T) {
	sp := `<p:sp><p:nvSpPr><p:cNvPr id="2" name="shadow"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>` +
		`<p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="1000" cy="1000"/></a:xfrm>` +
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>` +
		`<a:effectLst><a:glow rad="80000"><a:srgbClr val="FF8800"/></a:glow></a:effectLst>` +
		`</p:spPr></p:sp>`
	p := geomDeckWith(t, sp)
	defer p.Close()
	sh := findShapeByName(t, p, "shadow").(*AutoShape)
	if err := sh.SetShadow(ShadowSpec{
		BlurRadius: 40000, Distance: 20000, Direction: 5400000,
		Color: ColorSpec{RGB: "000000"}, Alpha: NewOptional(0.5), Align: "ctr",
	}); err != nil {
		t.Fatalf("SetShadow: %v", err)
	}
	raw, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if !strings.Contains(string(raw), `<a:outerShdw blurRad="40000" dist="20000" dir="5400000" algn="ctr">`) ||
		!strings.Contains(string(raw), `<a:glow rad="80000">`) ||
		!strings.Contains(string(raw), `<a:alpha val="50000"/>`) {
		t.Fatalf("shadow XML missing: %s", raw)
	}
	e, _, err := sh.Effects()
	if err != nil || len(e.Effects) != 2 || e.Effects[0].Kind != EffectGlow || e.Effects[1].Kind != EffectOuterShadow {
		t.Fatalf("effects = %+v, %v", e.Effects, err)
	}
	if e.Effects[1].Alpha != 0.5 || e.Effects[1].Angle != 5400000 {
		t.Fatalf("outer shadow = %+v", e.Effects[1])
	}
	if err := sh.ClearShadow(); err != nil {
		t.Fatalf("ClearShadow: %v", err)
	}
	raw, _ = PartBytes(p, "/ppt/slides/slide1.xml")
	if strings.Contains(string(raw), "outerShdw") || !strings.Contains(string(raw), "glow") {
		t.Fatalf("clear shadow wrong: %s", raw)
	}
	if err := sh.ClearShadow(); err != nil {
		t.Fatalf("second ClearShadow: %v", err)
	}
}

func TestSetShadow_NoEffectLst(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000, Height: 1000, Geometry: "rect", Name: "s"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := sh.SetShadow(ShadowSpec{Distance: 10000}); err != nil {
		t.Fatalf("SetShadow: %v", err)
	}
	raw, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if !strings.Contains(string(raw), `<a:effectLst><a:outerShdw dist="10000"><a:srgbClr val="000000"></a:srgbClr></a:outerShdw></a:effectLst>`) {
		t.Fatalf("shadow XML = %s", raw)
	}
	e, _, err := sh.Effects()
	if err != nil || len(e.Effects) != 1 || e.Effects[0].Kind != EffectOuterShadow {
		t.Fatalf("effects = %+v, %v", e.Effects, err)
	}
}

func TestSetShadow_RejectsInvalidWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000, Height: 1000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	before, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	rev := p.Revision()
	for _, spec := range []ShadowSpec{
		{BlurRadius: -1},
		{Distance: -1},
		{Alpha: NewOptional(1.5)},
		{Alpha: NewOptional(-0.1)},
		{Align: "middle"},
		{Color: ColorSpec{RGB: "XYZ"}},
		{Color: ColorSpec{RGB: "000000", Scheme: "accent1"}},
	} {
		if err := sh.SetShadow(spec); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("spec %+v err = %v", spec, err)
		}
	}
	after, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("invalid shadow left residue")
	}
}

func TestSetShadow_RejectsEffectDag(t *testing.T) {
	sp := `<p:sp><p:nvSpPr><p:cNvPr id="2" name="dag"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>` +
		`<p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="1000" cy="1000"/></a:xfrm>` +
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:effectDag/></p:spPr></p:sp>`
	p := geomDeckWith(t, sp)
	defer p.Close()
	sh := findShapeByName(t, p, "dag").(*AutoShape)
	if err := sh.SetShadow(ShadowSpec{Distance: 1000}); !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetShadow_UnsupportedGraphicFrame(t *testing.T) {
	p := tableDeck(t, tableFrame("4", "", []string{"1000"}, tableRow("500", tableCell("", "A"))), "")
	defer p.Close()
	tb := firstTable(t, p)
	if err := tb.SetShadow(ShadowSpec{Distance: 1000}); !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("table shadow err = %v", err)
	}
}

func TestSetGlowSoftEdgeReflection(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000, Height: 1000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := sh.SetGlow(GlowSpec{Radius: 30000, Color: ColorSpec{Scheme: "accent1"}, Alpha: NewOptional(0.5)}); err != nil {
		t.Fatalf("SetGlow: %v", err)
	}
	if err := sh.SetSoftEdge(SoftEdgeSpec{Radius: 20000}); err != nil {
		t.Fatalf("SetSoftEdge: %v", err)
	}
	if err := sh.SetReflection(ReflectionSpec{
		BlurRadius: 10000, StartOpacity: NewOptional(0.4), EndOpacity: NewOptional(0.1),
		StartPosition: NewOptional(0.2), EndPosition: NewOptional(0.9),
		Direction: 5400000, FadeDirection: 10800000, Align: "b", RotWithShape: NewOptional(false),
	}); err != nil {
		t.Fatalf("SetReflection: %v", err)
	}
	raw, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	xml := string(raw)
	for _, want := range []string{
		`<a:glow rad="30000"><a:schemeClr val="accent1"><a:alpha val="50000"/></a:schemeClr></a:glow>`,
		`<a:softEdge rad="20000"/>`,
		`<a:reflection blurRad="10000" stA="40000" stPos="20000" endA="10000" endPos="90000" dir="5400000" fadeDir="10800000" algn="b" rotWithShape="0"/>`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("XML missing %q: %s", want, xml)
		}
	}
	e, _, err := sh.Effects()
	if err != nil || len(e.Effects) != 3 {
		t.Fatalf("effects = %+v, %v", e.Effects, err)
	}
	if e.Effects[0].Kind != EffectGlow || e.Effects[0].StandardDeviation != 30000 || e.Effects[0].Color.Spec.Scheme != "accent1" {
		t.Fatalf("glow = %+v", e.Effects[0])
	}
	if e.Effects[1].Kind != EffectSoftEdge || e.Effects[1].StandardDeviation != 20000 {
		t.Fatalf("softEdge = %+v", e.Effects[1])
	}
	r := e.Effects[2]
	if r.Kind != EffectReflection || r.StandardDeviation != 10000 || r.StartOpacity != 0.4 ||
		r.EndOpacity != 0.1 || r.Direction != 5400000 || r.FadeDirection != 10800000 {
		t.Fatalf("reflection = %+v", r)
	}
	if err := sh.ClearGlow(); err != nil {
		t.Fatalf("ClearGlow: %v", err)
	}
	if err := sh.ClearSoftEdge(); err != nil {
		t.Fatalf("ClearSoftEdge: %v", err)
	}
	if err := sh.ClearReflection(); err != nil {
		t.Fatalf("ClearReflection: %v", err)
	}
	e, _, err = sh.Effects()
	if err != nil || len(e.Effects) != 0 {
		t.Fatalf("effects after clear = %+v, %v", e.Effects, err)
	}
}

func TestSetEffects_RejectsInvalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000, Height: 1000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	before, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	rev := p.Revision()
	for _, f := range []func() error{
		func() error { return sh.SetGlow(GlowSpec{Radius: -1}) },
		func() error { return sh.SetGlow(GlowSpec{Alpha: NewOptional(2.0)}) },
		func() error { return sh.SetGlow(GlowSpec{Color: ColorSpec{RGB: "BAD"}}) },
		func() error { return sh.SetSoftEdge(SoftEdgeSpec{Radius: -1}) },
		func() error { return sh.SetReflection(ReflectionSpec{BlurRadius: -1}) },
		func() error { return sh.SetReflection(ReflectionSpec{Align: "middle"}) },
		func() error { return sh.SetReflection(ReflectionSpec{StartOpacity: NewOptional(1.5)}) },
	} {
		if err := f(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("err = %v", err)
		}
	}
	after, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("invalid effect left residue")
	}
}

func TestSetInnerShadowAndFillOverlay(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000, Height: 1000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := sh.SetInnerShadow(InnerShadowSpec{
		BlurRadius: 20000, Distance: 10000, Direction: 2700000,
		Color: ColorSpec{Scheme: "accent2"}, Alpha: NewOptional(0.6),
	}); err != nil {
		t.Fatalf("SetInnerShadow: %v", err)
	}
	if err := sh.SetFillOverlay(FillOverlaySpec{
		Color: ColorSpec{RGB: "00FF00"}, Alpha: NewOptional(0.3), Blend: "mult",
	}); err != nil {
		t.Fatalf("SetFillOverlay: %v", err)
	}
	raw, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	xml := string(raw)
	for _, want := range []string{
		`<a:innerShdw blurRad="20000" dist="10000" dir="2700000"><a:schemeClr val="accent2"><a:alpha val="60000"/></a:schemeClr></a:innerShdw>`,
		`<a:fillOverlay blend="mult"><a:solidFill><a:srgbClr val="00FF00"><a:alpha val="30000"/></a:srgbClr></a:solidFill></a:fillOverlay>`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("XML missing %q: %s", want, xml)
		}
	}
	e, _, err := sh.Effects()
	if err != nil || len(e.Effects) != 2 {
		t.Fatalf("effects = %+v, %v", e.Effects, err)
	}
	if e.Effects[0].Kind != EffectInnerShadow || e.Effects[0].BlurRadius != 20000 || e.Effects[0].Distance != 10000 {
		t.Fatalf("inner shadow = %+v", e.Effects[0])
	}
	if e.Effects[1].Kind != EffectFillOverlay || e.Effects[1].Color.Spec.RGB != "00FF00" || e.Effects[1].BlendMode != "mult" {
		t.Fatalf("fill overlay = %+v", e.Effects[1])
	}
	if err := sh.ClearInnerShadow(); err != nil {
		t.Fatalf("ClearInnerShadow: %v", err)
	}
	if err := sh.ClearFillOverlay(); err != nil {
		t.Fatalf("ClearFillOverlay: %v", err)
	}
	e, _, err = sh.Effects()
	if err != nil || len(e.Effects) != 0 {
		t.Fatalf("effects after clear = %+v, %v", e.Effects, err)
	}
}

func TestSetInnerShadowFillOverlayRejectsInvalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000, Height: 1000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	before, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	rev := p.Revision()
	for _, f := range []func() error{
		func() error { return sh.SetInnerShadow(InnerShadowSpec{BlurRadius: -1}) },
		func() error { return sh.SetInnerShadow(InnerShadowSpec{Distance: -1}) },
		func() error { return sh.SetInnerShadow(InnerShadowSpec{Alpha: NewOptional(1.1)}) },
		func() error { return sh.SetFillOverlay(FillOverlaySpec{Blend: "add"}) },
		func() error { return sh.SetFillOverlay(FillOverlaySpec{Alpha: NewOptional(-0.1)}) },
		func() error { return sh.SetFillOverlay(FillOverlaySpec{Color: ColorSpec{RGB: "NO"}}) },
	} {
		if err := f(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("err = %v", err)
		}
	}
	after, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("invalid inner/fill overlay left residue")
	}
}

func TestSetBlur(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	sh, err := s.AddAutoShape(AutoShapeSpec{X: 0, Y: 0, Width: 1000, Height: 1000, Geometry: "rect"})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	if err := sh.SetBlur(BlurSpec{Radius: 15000, Grow: true}); err != nil {
		t.Fatalf("SetBlur: %v", err)
	}
	raw, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if !strings.Contains(string(raw), `<a:blur rad="15000" grow="1"/>`) {
		t.Fatalf("blur XML = %s", raw)
	}
	e, _, err := sh.Effects()
	if err != nil || len(e.Effects) != 1 || e.Effects[0].Kind != EffectBlur || e.Effects[0].BlurRadius != 15000 || !e.Effects[0].Grow {
		t.Fatalf("blur effects = %+v, %v", e.Effects, err)
	}
	if err := sh.ClearBlur(); err != nil {
		t.Fatalf("ClearBlur: %v", err)
	}
	e, _, err = sh.Effects()
	if err != nil || len(e.Effects) != 0 {
		t.Fatalf("effects after clear = %+v, %v", e.Effects, err)
	}
	before, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if err := sh.SetBlur(BlurSpec{Radius: -1}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("negative radius err = %v", err)
	}
	after, _ := PartBytes(p, "/ppt/slides/slide1.xml")
	if string(before) != string(after) {
		t.Fatal("invalid blur left residue")
	}
}
