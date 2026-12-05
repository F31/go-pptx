package pptx

import (
	"strings"

	textpkg "github.com/F31/go-pptx/v2/internal/document/text"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// ThemeFontSlots 是主题拉丁/东亚/复杂文种字体名（空串表示不修改）。
type ThemeFontSlots struct {
	Latin         string
	EastAsian     string
	ComplexScript string
}

// ThemeFonts 是 major/minor 字体方案写侧。
type ThemeFonts struct {
	Major ThemeFontSlots
	Minor ThemeFontSlots
}

// ThemeColors 是 12 色主题方案写侧；ColorSpec.Valid=false 表示不修改。
type ThemeColors struct {
	Dk1, Lt1, Dk2, Lt2                 ColorSpec
	Accent1, Accent2, Accent3, Accent4 ColorSpec
	Accent5, Accent6                   ColorSpec
	Hyperlink, FollowedHyperlink       ColorSpec
}

// ThemeRef 是主题 Part 的受控引用。
//
// Stable: 字段集与现有方法在 v2.3 后保持稳定；仅允许追加。
type ThemeRef struct {
	p    *Presentation
	part opc.PartName
}

// Theme 返回第一个 slideMaster 关联的主题句柄。
func (p *Presentation) Theme() (*ThemeRef, error) {
	if p.closed {
		return nil, Annotate(ErrClosed, "Presentation.Theme")
	}
	masters, err := p.listMasterParts()
	if err != nil {
		return nil, Annotate(err, "Presentation.Theme")
	}
	for _, m := range masters {
		rels, ok, err := p.relsOf(m)
		if err != nil {
			return nil, Annotate(err, "Presentation.Theme")
		}
		if !ok {
			continue
		}
		for _, r := range rels {
			if r.Mode == opc.TargetInternal && r.Type == opc.RelTheme && r.TargetPart != "" {
				return &ThemeRef{p: p, part: r.TargetPart}, nil
			}
		}
	}
	return nil, &OperationError{Op: "Presentation.Theme", Message: "theme part not found", Err: ErrNotFound}
}

// PartName 返回主题 Part 名。
func (t *ThemeRef) PartName() opc.PartName {
	if t == nil {
		return ""
	}
	return t.part
}

// SetFonts 写入 themeElements/fontScheme 的 major/minor 字体。
func (t *ThemeRef) SetFonts(fonts ThemeFonts) error {
	const op = "Theme.SetFonts"
	if t == nil || t.p == nil || t.p.closed {
		return Annotate(ErrClosed, op)
	}
	if err := validateThemeFontSlots(fonts.Major); err != nil {
		return Annotate(err, op)
	}
	if err := validateThemeFontSlots(fonts.Minor); err != nil {
		return Annotate(err, op)
	}
	doc, err := t.p.docOf(t.part)
	if err != nil {
		return Annotate(err, op)
	}
	fs := themeElement(doc, "fontScheme")
	if fs == nil {
		return &OperationError{Op: op, Part: string(t.part), Message: "theme has no fontScheme", Err: ErrMalformedPackage}
	}
	var patches []xmlstore.SpanPatch
	for _, item := range []struct {
		name  string
		slots ThemeFontSlots
	}{{"majorFont", fonts.Major}, {"minorFont", fonts.Minor}} {
		f := childOfKind(doc, fs, nsDrawingML, item.name, 0)
		if f == nil {
			continue
		}
		for slotIndex, slot := range []struct {
			local string
			value string
		}{{"latin", item.slots.Latin}, {"ea", item.slots.EastAsian}, {"cs", item.slots.ComplexScript}} {
			if slot.value == "" {
				continue
			}
			child := childOfKind(doc, f, nsDrawingML, slot.local, 0)
			if child != nil {
				p, err := textpkg.SetAttrPatch(child, "typeface", slot.value, "a")
				if err != nil {
					return Annotate(err, op)
				}
				if p != nil {
					patches = append(patches, *p)
				}
				continue
			}
			insert := `<a:` + slot.local + ` typeface="` + slot.value + `"/>`
			patches = append(patches, insertFontSlot(doc, f, slotIndex, insert)...)
		}
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	return applySinglePartPatch(t.p, t.part, out)
}

// SetColors 写入 themeElements/clrScheme 的 12 色方案；零值颜色跳过。
func (t *ThemeRef) SetColors(colors ThemeColors) error {
	const op = "Theme.SetColors"
	if t == nil || t.p == nil || t.p.closed {
		return Annotate(ErrClosed, op)
	}
	doc, err := t.p.docOf(t.part)
	if err != nil {
		return Annotate(err, op)
	}
	cs := themeElement(doc, "clrScheme")
	if cs == nil {
		return &OperationError{Op: op, Part: string(t.part), Message: "theme has no clrScheme", Err: ErrMalformedPackage}
	}
	items := []struct {
		local string
		color ColorSpec
	}{
		{"dk1", colors.Dk1}, {"lt1", colors.Lt1}, {"dk2", colors.Dk2}, {"lt2", colors.Lt2},
		{"accent1", colors.Accent1}, {"accent2", colors.Accent2}, {"accent3", colors.Accent3},
		{"accent4", colors.Accent4}, {"accent5", colors.Accent5}, {"accent6", colors.Accent6},
		{"hlink", colors.Hyperlink}, {"folHlink", colors.FollowedHyperlink},
	}
	var patches []xmlstore.SpanPatch
	for _, item := range items {
		if !item.color.Valid() {
			continue
		}
		clr, err := colorFragment("a", item.color, Optional[float64]{})
		if err != nil {
			return Annotate(err, op)
		}
		slot := childOfKind(doc, cs, nsDrawingML, item.local, 0)
		if slot == nil {
			insert := `<a:` + item.local + `>` + clr + `</a:` + item.local + `>`
			patches = append(patches, insertColorSlot(doc, cs, item.local, insert)...)
			continue
		}
		patches = append(patches, xmlstore.SpanPatch{Start: slot.OpenEnd, End: slot.CloseStart, Replacement: []byte(clr)})
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	return applySinglePartPatch(t.p, t.part, out)
}

func themeElement(doc *xmlstore.XMLDocument, local string) *xmlstore.NodeRecord {
	root := doc.Root()
	if root == nil {
		return nil
	}
	te := childOfKind(doc, root, nsDrawingML, "themeElements", 0)
	if te == nil {
		return nil
	}
	return childOfKind(doc, te, nsDrawingML, local, 0)
}

func validateThemeFontSlots(s ThemeFontSlots) error {
	for _, v := range []string{s.Latin, s.EastAsian, s.ComplexScript} {
		if v == "" {
			continue
		}
		if len(v) > 255 || strings.ContainsAny(v, "<>&\"") {
			return &OperationError{Op: "Theme.SetFonts", Message: "invalid font typeface", Err: ErrInvalidArgument}
		}
	}
	return nil
}

func insertFontSlot(doc *xmlstore.XMLDocument, parent *xmlstore.NodeRecord, slotIndex int, frag string) []xmlstore.SpanPatch {
	order := []string{"latin", "ea", "cs", "font"}
	for _, cid := range parent.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML {
			continue
		}
		for i, want := range order {
			if c.Local() == want && i > slotIndex {
				p, err := xmlstore.InsertBefore(c, []byte(frag))
				if err != nil {
					return nil
				}
				return []xmlstore.SpanPatch{p}
			}
		}
	}
	p, err := xmlstore.AppendChild(parent, []byte(frag))
	if err != nil {
		return nil
	}
	return []xmlstore.SpanPatch{p}
}

func insertColorSlot(doc *xmlstore.XMLDocument, parent *xmlstore.NodeRecord, local, frag string) []xmlstore.SpanPatch {
	order := []string{"dk1", "lt1", "dk2", "lt2", "accent1", "accent2", "accent3", "accent4", "accent5", "accent6", "hlink", "folHlink"}
	pos := 0
	for i, v := range order {
		if v == local {
			pos = i
			break
		}
	}
	for _, cid := range parent.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML {
			continue
		}
		for i, v := range order {
			if c.Local() == v && i > pos {
				p, _ := xmlstore.InsertBefore(c, []byte(frag))
				return []xmlstore.SpanPatch{p}
			}
		}
	}
	p, err := xmlstore.AppendChild(parent, []byte(frag))
	if err != nil {
		return nil
	}
	return []xmlstore.SpanPatch{p}
}
