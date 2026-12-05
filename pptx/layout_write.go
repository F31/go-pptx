package pptx

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// MaxLayouts 是单个文档允许的最大版式数（含标准版式）。
const MaxLayouts = 256

// PlaceholderSpec 描述新 version 版式中的占位符。
// Kind: title / ctrTitle / body / obj / subTitle / dt / ftr / sldNum。
// Index 大于 0 时写 p:ph@idx；title/ctrTitle 通常不写 idx。
type PlaceholderSpec struct {
	Kind  string
	Index uint32
	Rect  Rect
}

// LayoutSpec 描述在现有 master 上创建的新版式。Background 只支持
// FillSpec（solid/gradient）；图片背景请在创建后调用 LayoutRef.SetBackground。
type LayoutSpec struct {
	Name         string
	Placeholders []PlaceholderSpec
	Background   *FillSpec
}

var layoutPlaceholderAllowed = map[string]bool{
	"title": true, "ctrTitle": true, "body": true, "obj": true,
	"subTitle": true, "dt": true, "ftr": true, "sldNum": true,
}

// AddLayout 在 master 上创建版式，并同步更新关系流、sldLayoutIdLst 与
// Content Types。返回的新 LayoutRef 在事务提交后有效。
func (m *MasterRef) AddLayout(spec LayoutSpec) (*LayoutRef, error) {
	const op = "MasterRef.AddLayout"
	if m == nil || m.p == nil || m.p.closed {
		return nil, Annotate(ErrClosed, op)
	}
	if err := validateLayoutSpec(spec); err != nil {
		return nil, Annotate(err, op)
	}
	p := m.p
	layouts, err := p.Layouts()
	if err != nil {
		return nil, Annotate(err, op)
	}
	if len(layouts) >= MaxLayouts {
		return nil, &OperationError{Op: op, Message: "layout count exceeds MaxLayouts", Err: ErrLimitExceeded}
	}
	idx := nextPartSeq(p, "/ppt/slideLayouts/slideLayout", ".xml")
	part := opc.PartName("/ppt/slideLayouts/slideLayout" + strconv.Itoa(idx) + ".xml")
	if p.hasPartCurrent(part) || p.addedParts[part].Content != nil {
		return nil, &OperationError{Op: op, Part: string(part), Message: "layout part already exists", Err: ErrConcurrentModification}
	}
	relsPart := relsPart(part)

	// master 文档与关系流。
	masterDoc, err := p.docOf(m.part)
	if err != nil {
		return nil, Annotate(err, op)
	}
	masterRelsBase, err := relsXML(p, m.part)
	if err != nil {
		return nil, Annotate(err, op)
	}
	if masterRelsBase == nil {
		return nil, &OperationError{Op: op, Part: string(m.part), Message: "master has no relationships", Err: ErrMalformedPackage}
	}
	layoutID, err := nextLayoutID(masterDoc)
	if err != nil {
		return nil, Annotate(err, op)
	}
	rid := nextRID(masterRelsBase)
	masterRelsOut := insertRel(masterRelsBase,
		`<Relationship Id="`+rid+`" Type="`+opc.RelSlideLayout+`" Target="../slideLayouts/`+slideName(part)+`"/>`)

	masterOut, err := appendLayoutID(masterDoc, layoutID, rid)
	if err != nil {
		return nil, Annotate(err, op)
	}
	layoutXML := xmlDecl + buildLayoutXML(spec)
	layoutRels := xmlDecl + `<Relationships xmlns="` + nsPkgRels + `">` +
		`<Relationship Id="rId1" Type="` + opc.RelSlideMaster + `" Target="../slideMasters/` + slideName(m.part) + `"/>` +
		`</Relationships>`
	ops := []editplan.Operation{
		editplan.Add(part, []byte(layoutXML), ctSlideLayout),
		editplan.Add(relsPart, []byte(layoutRels), ""),
		editplan.Patch(m.part, masterOut),
		editplan.Patch(relsPartName(m.part), masterRelsOut),
	}
	if err := applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return nil, Annotate(err, op)
	}
	return &LayoutRef{p: p, part: part}, nil
}

// RemoveUnusedLayouts 删除未被任何页面引用的版式；保留标准四版式。
func (p *Presentation) RemoveUnusedLayouts() (int, error) {
	const op = "Presentation.RemoveUnusedLayouts"
	if p.closed {
		return 0, Annotate(ErrClosed, op)
	}
	masters, err := p.listMasterParts()
	if err != nil {
		return 0, Annotate(err, op)
	}
	used, err := p.usedLayoutParts()
	if err != nil {
		return 0, Annotate(err, op)
	}
	removed := 0
	for _, master := range masters {
		rels, ok, err := p.relsOf(master)
		if err != nil {
			return removed, Annotate(err, op)
		}
		if !ok {
			continue
		}
		for _, rel := range rels {
			if rel.Mode != opc.TargetInternal || rel.Type != opc.RelSlideLayout || rel.TargetPart == "" {
				continue
			}
			if used[rel.TargetPart] || standardLayoutName(layoutNameOf(p, rel.TargetPart)) {
				continue
			}
			if err := p.removeLayout(master, rel.TargetPart, rel.ID); err != nil {
				return removed, Annotate(err, op)
			}
			removed++
		}
	}
	return removed, nil
}

func (p *Presentation) usedLayoutParts() (map[opc.PartName]bool, error) {
	out := map[opc.PartName]bool{}
	slides, err := p.Slides()
	if err != nil {
		return nil, err
	}
	for _, s := range slides {
		rels, ok, err := p.relsOf(s.part)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		for _, r := range rels {
			if r.Type == opc.RelSlideLayout && r.TargetPart != "" {
				out[r.TargetPart] = true
			}
		}
	}
	return out, nil
}

func (p *Presentation) removeLayout(master, layout opc.PartName, rid string) error {
	masterDoc, err := p.docOf(master)
	if err != nil {
		return err
	}
	masterRels, err := relsXML(p, master)
	if err != nil {
		return err
	}
	masterRelsOut := removeRelEntry(masterRels, rid)
	masterOut, err := removeLayoutID(masterDoc, rid)
	if err != nil {
		return err
	}
	layoutRels := relsPart(layout)
	ops := []editplan.Operation{
		editplan.Patch(master, masterOut),
		editplan.Patch(relsPartName(master), masterRelsOut),
		editplan.Delete(layout),
	}
	if p.hasPartCurrent(layoutRels) || p.addedParts[layoutRels].Content != nil {
		ops = append(ops, editplan.Delete(layoutRels))
	}
	return applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...))
}

func validateLayoutSpec(spec LayoutSpec) error {
	if strings.TrimSpace(spec.Name) == "" || len(spec.Name) > 255 || strings.ContainsAny(spec.Name, "<>&\"") {
		return &OperationError{Op: "AddLayout", Message: "invalid layout name", Err: ErrInvalidArgument}
	}
	seenIdx := map[uint32]bool{}
	for _, ph := range spec.Placeholders {
		if !layoutPlaceholderAllowed[ph.Kind] {
			return &OperationError{Op: "AddLayout", Message: "unsupported placeholder kind " + ph.Kind, Err: ErrUnsupportedEdit}
		}
		if ph.Rect.W <= 0 || ph.Rect.H <= 0 {
			return &OperationError{Op: "AddLayout", Message: "placeholder rect must have positive size", Err: ErrInvalidArgument}
		}
		if ph.Index > 0 {
			if seenIdx[ph.Index] {
				return &OperationError{Op: "AddLayout", Message: "duplicate placeholder index", Err: ErrValidationFailed}
			}
			seenIdx[ph.Index] = true
		}
	}
	if spec.Background != nil {
		if err := validateFillSpec(*spec.Background); err != nil {
			return err
		}
		if spec.Background.Kind == FillNone {
			return &OperationError{Op: "AddLayout", Message: "background Fill cannot be none", Err: ErrInvalidArgument}
		}
	}
	return nil
}

func buildLayoutXML(spec LayoutSpec) string {
	var b strings.Builder
	b.WriteString(`<p:sldLayout xmlns:a="` + nsDrawingML + `" xmlns:r="` + nsOfficeDocument + `" xmlns:p="` + nsPresentationML + `"><p:cSld name="` + spec.Name + `">`)
	if spec.Background != nil {
		if f, err := buildFillFragment("a", *spec.Background); err == nil {
			b.WriteString(`<p:bg><p:bgPr>` + f + `<a:effectLst/></p:bgPr></p:bg>`)
		}
	}
	b.WriteString(`<p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>`)
	for i, ph := range spec.Placeholders {
		b.WriteString(layoutPlaceholderFragment(uint32(i+2), ph))
	}
	b.WriteString(`</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>`)
	return b.String()
}

func layoutPlaceholderFragment(id uint32, ph PlaceholderSpec) string {
	attrs := ""
	if ph.Kind != "title" && ph.Kind != "ctrTitle" && ph.Index > 0 {
		attrs = ` idx="` + strconv.FormatInt(int64(ph.Index), 10) + `"`
	}
	typ := ` type="` + ph.Kind + `"`
	return `<p:sp><p:nvSpPr><p:cNvPr id="` + strconv.FormatInt(int64(id), 10) + `" name="` + ph.Kind + `"/>` +
		`<p:cNvSpPr/><p:nvPr><p:ph` + typ + attrs + `/></p:nvPr></p:nvSpPr>` +
		`<p:spPr><a:xfrm><a:off x="` + strconv.FormatInt(int64(ph.Rect.X), 10) + `" y="` + strconv.FormatInt(int64(ph.Rect.Y), 10) + `"/>` +
		`<a:ext cx="` + strconv.FormatInt(int64(ph.Rect.W), 10) + `" cy="` + strconv.FormatInt(int64(ph.Rect.H), 10) + `"/></a:xfrm>` +
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>` +
		`<p:txBody><a:bodyPr/><a:lstStyle/><a:p/></p:txBody></p:sp>`
}

func nextLayoutID(doc *xmlstore.XMLDocument) (int64, error) {
	max := int64(2147483648)
	for _, lid := range doc.Elements(nsPresentationML, "sldLayoutIdLst") {
		lst := doc.Node(lid)
		for _, cid := range lst.Children {
			c := doc.Node(cid)
			if c.Namespace != nsPresentationML || c.Local() != "sldLayoutId" {
				continue
			}
			v, ok := c.Attr("", "id")
			if !ok {
				continue
			}
			n, err := strconv.ParseInt(v, 10, 64)
			if err == nil && n > max {
				max = n
			}
		}
	}
	if max >= 4294967295 {
		return 0, &OperationError{Op: "AddLayout", Message: "layout id exhausted", Err: ErrLimitExceeded}
	}
	return max + 1, nil
}

func appendLayoutID(doc *xmlstore.XMLDocument, id int64, rid string) ([]byte, error) {
	for _, lid := range doc.Elements(nsPresentationML, "sldLayoutIdLst") {
		lst := doc.Node(lid)
		frag := `<p:sldLayoutId id="` + strconv.FormatInt(id, 10) + `" r:id="` + rid + `"/>`
		patch, err := xmlstore.AppendChild(lst, []byte(frag))
		if err != nil {
			return nil, err
		}
		return xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	}
	return nil, &OperationError{Op: "AddLayout", Message: "master has no sldLayoutIdLst", Err: ErrMalformedPackage}
}

func removeLayoutID(doc *xmlstore.XMLDocument, rid string) ([]byte, error) {
	var patches []xmlstore.SpanPatch
	for _, lid := range doc.Elements(nsPresentationML, "sldLayoutIdLst") {
		lst := doc.Node(lid)
		for _, cid := range lst.Children {
			c := doc.Node(cid)
			if c.Namespace != nsPresentationML || c.Local() != "sldLayoutId" {
				continue
			}
			if v, ok := c.Attr(nsOfficeDocument, "id"); ok && v == rid {
				patches = append(patches, xmlstore.SpanPatch{Start: c.Source.Start, End: c.Source.End})
			}
		}
	}
	if len(patches) == 0 {
		return doc.Original(), nil
	}
	return xmlstore.ApplyPatches(doc.Original(), patches)
}

func layoutNameOf(p *Presentation, part opc.PartName) string {
	doc, err := p.docOf(part)
	if err != nil {
		return ""
	}
	cSld := childOfKind(doc, doc.Root(), nsPresentationML, "cSld", 0)
	if cSld == nil {
		return ""
	}
	v, _ := cSld.Attr("", "name")
	return v
}

func standardLayoutName(name string) bool {
	switch name {
	case "Blank", "Title Slide", "Title and Content", "Two Content":
		return true
	}
	return false
}

func relsPartName(part opc.PartName) opc.PartName { return relsPart(part) }
