package pptx

// 本文件是 LINK-01 的最小写侧：形状/文本 Run 的外部 URL 与内部页面跳转。
// 所有写入复用 slide rels + xmlstore 单事务；不引入第二套写路径。

import (
	"net/url"
	"strings"

	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/textutil"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

const relHyperlink = opc.RelTypePrefix + "hyperlink"

// LinkSpec 是超链接写侧：URL 与 SlideID 二选一。
type LinkSpec struct {
	// URL 是外部目标；仅允许 http/https/mailto/tel。
	URL string
	// SlideID 是内部页面跳转目标（0 表示不跳页）。
	SlideID SlideID
	// Tooltip 是可选悬停提示。
	Tooltip string
}

// SetLink 给形状写超链接（外部 URL 或内部页面跳转）。
func (a *AutoShape) SetLink(spec LinkSpec) error {
	return a.setLink("AutoShape.SetLink", spec)
}

// Link 读回形状超链接；无链接返回零值。
func (a *AutoShape) Link() (LinkSpec, error) {
	return a.link("AutoShape.Link")
}

// SetLink 给图片写超链接。
func (p *PictureShape) SetLink(spec LinkSpec) error {
	return p.setLink("PictureShape.SetLink", spec)
}

// Link 读回图片超链接；无链接返回零值。
func (p *PictureShape) Link() (LinkSpec, error) {
	return p.link("PictureShape.Link")
}

// SetLink 给文本 Run 写超链接。
func (r *TextRun) SetLink(spec LinkSpec) error {
	const op = "TextRun.SetLink"
	doc, run, err := r.locateRun()
	if err != nil {
		return Annotate(err, op)
	}
	rid, entry, err := r.p.linkRelation(r.part, spec)
	if err != nil {
		return Annotate(err, op)
	}
	prefix := run.QName.Prefix
	if prefix == "" {
		prefix = "a"
	}
	frag, err := buildHlinkFragment(prefix, rid, spec)
	if err != nil {
		return Annotate(err, op)
	}
	rPr := childOfKind(doc, run, nsDrawingML, "rPr", 0)
	var patch xmlstore.SpanPatch
	if rPr == nil {
		patch, err = insertRunRPrLink(doc, run, prefix, frag)
	} else {
		patch, err = setLinkChild(doc, rPr, "hlinkClick", frag)
	}
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	ops := []editplan.Operation{editplan.Patch(r.part, out)}
	if entry != "" {
		rels, err := r.p.relsWithEntry(r.part, entry)
		if err != nil {
			return Annotate(err, op)
		}
		ops = append(ops, relsPlanOp(r.p, r.part, rels))
	}
	if err := applyMultiPartPlan(r.p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return Annotate(err, op)
	}
	return nil
}

// Link 读回文本 Run 的超链接；无链接返回零值。
func (r *TextRun) Link() (LinkSpec, error) {
	const op = "TextRun.Link"
	doc, run, err := r.locateRun()
	if err != nil {
		return LinkSpec{}, Annotate(err, op)
	}
	rPr := childOfKind(doc, run, nsDrawingML, "rPr", 0)
	if rPr == nil {
		return LinkSpec{}, nil
	}
	h := childOfKind(doc, rPr, nsDrawingML, "hlinkClick", 0)
	return r.p.readLink(r.part, doc, h, op)
}

func (s *shapeNode) setLink(op string, spec LinkSpec) error {
	doc, el, err := s.locate()
	if err != nil {
		return Annotate(err, op)
	}
	c := elementCNvPr(doc, el)
	if c == nil {
		return &OperationError{Op: op, Part: string(s.part), Message: "shape has no p:cNvPr", Err: ErrMalformedPackage}
	}
	rid, entry, err := s.p.linkRelation(s.part, spec)
	if err != nil {
		return Annotate(err, op)
	}
	frag, err := buildHlinkFragment("a", rid, spec)
	if err != nil {
		return Annotate(err, op)
	}
	patch, err := setLinkChild(doc, c, "hlinkClick", frag)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	ops := []editplan.Operation{editplan.Patch(s.part, out)}
	if entry != "" {
		rels, err := s.p.relsWithEntry(s.part, entry)
		if err != nil {
			return Annotate(err, op)
		}
		ops = append(ops, relsPlanOp(s.p, s.part, rels))
	}
	if err := applyMultiPartPlan(s.p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return Annotate(err, op)
	}
	return nil
}

func (s *shapeNode) link(op string) (LinkSpec, error) {
	doc, el, err := s.locate()
	if err != nil {
		return LinkSpec{}, Annotate(err, op)
	}
	c := elementCNvPr(doc, el)
	if c == nil {
		return LinkSpec{}, nil
	}
	h := childOfKind(doc, c, nsDrawingML, "hlinkClick", 0)
	return s.p.readLink(s.part, doc, h, op)
}

func (p *Presentation) linkRelation(part opc.PartName, spec LinkSpec) (string, string, error) {
	if err := validateLinkSpec(spec); err != nil {
		return "", "", err
	}
	relType, target, mode := "", "", opc.TargetInternal
	if spec.URL != "" {
		relType, target, mode = relHyperlink, spec.URL, opc.TargetExternal
	} else {
		targetSlide, err := p.SlideByID(spec.SlideID)
		if err != nil {
			return "", "", err
		}
		tp, err := targetSlide.partName()
		if err != nil {
			return "", "", err
		}
		relType, target = opc.RelSlide, relPartTarget(string(part), string(tp))
	}
	rels, has, err := p.relsOf(part)
	if err != nil {
		return "", "", err
	}
	if has {
		for _, r := range rels {
			if r.Type == relType && r.Target == target && r.Mode == mode {
				return r.ID, "", nil
			}
		}
	}
	data, err := relsXML(p, part)
	if err != nil {
		return "", "", err
	}
	esc, err := xmlstore.EscapeAttrValue(target, '"')
	if err != nil {
		return "", "", Annotate(mapXMLError(err), "link")
	}
	rid := nextRID(data)
	entry := `<Relationship Id="` + rid + `" Type="` + relType + `" Target="` + esc + `"`
	if mode == opc.TargetExternal {
		entry += ` TargetMode="External"`
	}
	entry += `/>`
	return rid, entry, nil
}

func relPartTarget(from, to string) string {
	fp := strings.Split(strings.TrimPrefix(from, "/"), "/")
	tp := strings.Split(strings.TrimPrefix(to, "/"), "/")
	if len(fp) > 0 {
		fp = fp[:len(fp)-1]
	}
	n := 0
	for n < len(fp) && n < len(tp) && fp[n] == tp[n] {
		n++
	}
	out := make([]string, 0, len(fp)-n+len(tp)-n)
	for i := n; i < len(fp); i++ {
		out = append(out, "..")
	}
	out = append(out, tp[n:]...)
	return strings.Join(out, "/")
}

func validateLinkSpec(spec LinkSpec) error {
	hasURL := strings.TrimSpace(spec.URL) != ""
	hasSlide := spec.SlideID != 0
	if hasURL == hasSlide {
		return &OperationError{Op: "SetLink", Message: "exactly one of URL or SlideID is required", Err: ErrInvalidArgument}
	}
	if hasURL {
		u, err := url.Parse(spec.URL)
		if err != nil || u.Scheme == "" {
			return &OperationError{Op: "SetLink", Message: "invalid URL", Err: ErrInvalidArgument}
		}
		switch strings.ToLower(u.Scheme) {
		case "http", "https", "mailto", "tel":
		default:
			return &OperationError{Op: "SetLink", Message: "unsupported URL scheme " + u.Scheme, Err: ErrUnsupportedEdit}
		}
	}
	if strings.ContainsAny(spec.Tooltip, "\x00\r\n") {
		return &OperationError{Op: "SetLink", Message: "invalid tooltip", Err: ErrInvalidArgument}
	}
	return nil
}

func buildHlinkFragment(prefix, rid string, spec LinkSpec) (string, error) {
	tip := ""
	if spec.Tooltip != "" {
		esc, err := xmlstore.EscapeAttrValue(spec.Tooltip, '"')
		if err != nil {
			return "", mapXMLError(err)
		}
		tip = ` tooltip="` + esc + `"`
	}
	action := ""
	if spec.SlideID != 0 {
		action = ` action="ppaction://hlinksldjump"`
	}
	return `<` + prefix + `:hlinkClick xmlns:r="` + nsOfficeDocument + `" r:id="` + rid + `"` + action + tip + `/>`, nil
}

func (p *Presentation) relsWithEntry(part opc.PartName, entry string) ([]byte, error) {
	data, err := relsXML(p, part)
	if err != nil {
		return nil, err
	}
	return insertRel(data, entry), nil
}

func (p *Presentation) readLink(part opc.PartName, doc *xmlstore.XMLDocument, h *xmlstore.NodeRecord, op string) (LinkSpec, error) {
	if h == nil {
		return LinkSpec{}, nil
	}
	rid, _ := h.Attr(nsOfficeDocument, "id")
	if rid == "" {
		return LinkSpec{}, nil
	}
	tip, _ := h.Attr("", "tooltip")
	rels, has, err := p.relsOf(part)
	if err != nil {
		return LinkSpec{}, Annotate(err, op)
	}
	if !has {
		return LinkSpec{}, nil
	}
	for _, r := range rels {
		if r.ID != rid {
			continue
		}
		if r.Type == relHyperlink {
			return LinkSpec{URL: r.Target, Tooltip: tip}, nil
		}
		if r.Type == opc.RelSlide && r.TargetPart != "" {
			slides, err := p.Slides()
			if err != nil {
				return LinkSpec{}, Annotate(err, op)
			}
			for _, s := range slides {
				sp, err := s.partName()
				if err == nil && sp == r.TargetPart {
					return LinkSpec{SlideID: s.ID(), Tooltip: tip}, nil
				}
			}
		}
	}
	return LinkSpec{}, nil
}

func setLinkChild(doc *xmlstore.XMLDocument, parent *xmlstore.NodeRecord, local, frag string) (xmlstore.SpanPatch, error) {
	if existing := childOfKind(doc, parent, nsDrawingML, local, 0); existing != nil {
		return xmlstore.SpanPatch{Start: existing.Source.Start, End: existing.Source.End, Replacement: []byte(frag)}, nil
	}
	if parent.SelfClosing() {
		end := parent.OpenEnd
		start := end - 2
		if start < 0 || string(doc.Original()[start:end]) != "/>" {
			return xmlstore.SpanPatch{}, &OperationError{Message: "malformed self-closing element", Err: ErrMalformedPackage}
		}
		tag := parent.QName.String()
		return xmlstore.SpanPatch{Start: start, End: end, Replacement: []byte(">" + frag + "</" + tag + ">")}, nil
	}
	for _, cid := range parent.Children {
		c := doc.Node(cid)
		if c.Namespace == nsDrawingML && c.Local() == "extLst" {
			return xmlstore.InsertBefore(c, []byte(frag))
		}
	}
	return xmlstore.AppendChild(parent, []byte(frag))
}

func insertRunRPrLink(doc *xmlstore.XMLDocument, run *xmlstore.NodeRecord, prefix, frag string) (xmlstore.SpanPatch, error) {
	rpr := `<` + prefix + `:rPr>` + frag + `</` + prefix + `:rPr>`
	if run.SelfClosing() {
		end := run.OpenEnd
		start := end - 2
		if start < 0 || string(doc.Original()[start:end]) != "/>" {
			return xmlstore.SpanPatch{}, &OperationError{Message: "malformed self-closing run", Err: ErrMalformedPackage}
		}
		return xmlstore.SpanPatch{Start: start, End: end, Replacement: []byte(">" + rpr + "</" + run.QName.String() + ">")}, nil
	}
	if first := textutil.FirstChildOf(doc, run); first != nil {
		return xmlstore.InsertBefore(first, []byte(rpr))
	}
	return xmlstore.AppendChild(run, []byte(rpr))
}
