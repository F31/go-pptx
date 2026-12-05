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
