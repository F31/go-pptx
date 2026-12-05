package pptx

import (
	"strings"
	"testing"
)

func TestTheme_SetFontsAndColors(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	theme, err := p.Theme()
	if err != nil {
		t.Fatalf("Theme: %v", err)
	}
	if err := theme.SetFonts(ThemeFonts{
		Major: ThemeFontSlots{Latin: "Aptos Display", EastAsian: "Microsoft YaHei"},
		Minor: ThemeFontSlots{Latin: "Aptos", ComplexScript: "Arial"},
	}); err != nil {
		t.Fatalf("SetFonts: %v", err)
	}
	if err := theme.SetColors(ThemeColors{
		Dk1:       ColorSpec{RGB: "111111"},
		Lt1:       ColorSpec{RGB: "FAFAFA"},
		Accent1:   ColorSpec{RGB: "0070C0"},
		Hyperlink: ColorSpec{RGB: "0563C1"},
	}); err != nil {
		t.Fatalf("SetColors: %v", err)
	}
	raw, err := p.partBytes(theme.PartName())
	if err != nil {
		t.Fatalf("PartBytes: %v", err)
	}
	xml := string(raw)
	for _, want := range []string{
		`<a:latin typeface="Aptos Display"/>`,
		`<a:ea typeface="Microsoft YaHei"/>`,
		`<a:cs typeface="Arial"/>`,
		`<a:srgbClr val="111111"/>`,
		`<a:srgbClr val="0070C0"/>`,
		`<a:fmtScheme`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("theme XML missing %q", want)
		}
	}
}

func TestTheme_InvalidFontRejected(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	theme, _ := p.Theme()
	if err := theme.SetFonts(ThemeFonts{Major: ThemeFontSlots{Latin: `bad"font`}}); err == nil {
		t.Fatal("invalid font should fail")
	}
}

func TestTheme_InsertMissingFontAndColorSlots(t *testing.T) {
	parts := minimalTemplateParts()
	theme := string(parts["/ppt/theme/theme1.xml"])
	theme = strings.Replace(theme, `<a:ea typeface=""/>`, ``, 1)
	theme = strings.Replace(theme, `<a:accent1><a:srgbClr val="4472C4"/></a:accent1>`, ``, 1)
	parts["/ppt/theme/theme1.xml"] = []byte(theme)
	p, err := New(WithNewTemplate(toStringMap(parts)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	tr, err := p.Theme()
	if err != nil {
		t.Fatalf("Theme: %v", err)
	}
	if err := tr.SetFonts(ThemeFonts{Major: ThemeFontSlots{EastAsian: "SimSun"}}); err != nil {
		t.Fatalf("SetFonts insert: %v", err)
	}
	if err := tr.SetColors(ThemeColors{Accent1: ColorSpec{RGB: "123456"}}); err != nil {
		t.Fatalf("SetColors insert: %v", err)
	}
	raw, _ := p.partBytes(tr.PartName())
	xml := string(raw)
	if !strings.Contains(xml, `<a:ea typeface="SimSun"/>`) || !strings.Contains(xml, `<a:accent1><a:srgbClr val="123456"/></a:accent1>`) {
		t.Fatalf("missing inserted slots: %s", xml)
	}
}
