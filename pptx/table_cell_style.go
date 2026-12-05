package pptx

import (
	"strconv"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// 本文件补齐单元格显式样式的读写对称：CellSpec 创建侧写入的边框/填充/
// 边距/锚点，可在既有表格句柄上读取、修改与清除。读取仅返回 a:tcPr 中的
// 显式值；样式库/主题回退仍由 Cell.EffectiveCellStyle 负责。

var cellBorderTags = []string{"lnL", "lnR", "lnT", "lnB", "lnTlToBr", "lnBlToTr"}

var cellFillTags = []string{"noFill", "solidFill", "gradFill", "blipFill", "pattFill", "grpFill"}

type tcPrAttr struct {
	name  string
	value string
}

// Borders 返回单元格 a:tcPr 中的显式边框；缺失侧为 nil。
func (c *Cell) Borders() (CellBordersSpec, error) {
	var out CellBordersSpec
	doc, _, pr, err := c.locateTcPr()
	if err != nil {
		return out, Annotate(err, "Cell.Borders")
	}
	if pr == nil {
		return out, nil
	}
	fields := []struct {
		tag string
		dst **BorderSpec
	}{
		{"lnL", &out.Left}, {"lnR", &out.Right}, {"lnT", &out.Top},
		{"lnB", &out.Bottom}, {"lnTlToBr", &out.TlToBr}, {"lnBlToTr", &out.BlToTr},
	}
	for _, f := range fields {
		n := childOfKind(doc, pr, nsDrawingML, f.tag, 0)
		if n == nil {
			continue
		}
		b := parseCellBorder(doc, n)
		*f.dst = &b
	}
	return out, nil
}

// SetBorders 替换单元格六向显式边框；nil 表示删除该侧。
func (c *Cell) SetBorders(spec CellBordersSpec) error {
	const op = "Cell.SetBorders"
	var children string
	for _, side := range []struct {
		tag string
		b   *BorderSpec
	}{
		{"lnL", spec.Left}, {"lnR", spec.Right}, {"lnT", spec.Top},
		{"lnB", spec.Bottom}, {"lnTlToBr", spec.TlToBr}, {"lnBlToTr", spec.BlToTr},
	} {
		if side.b == nil {
			continue
		}
		frag, err := borderLineXMLOp(op, side.tag, *side.b)
		if err != nil {
			return Annotate(err, op)
		}
		children += frag
	}
	doc, tc, pr, err := c.locateTcPr()
	if err != nil {
		return Annotate(err, op)
	}
	if pr == nil {
		if children == "" {
			return nil
		}
		p, err := insertCellTcPrPatch(doc, tc, `<a:tcPr>`+children+`</a:tcPr>`)
		if err != nil {
			return Annotate(err, op)
		}
		return c.apply([]xmlstore.SpanPatch{p}, op)
	}
	if pr.SelfClosing() {
		if children == "" {
			return nil
		}
		open, err := rewriteStartTag(pr, nil, nil, true)
		if err != nil {
			return Annotate(err, op)
		}
		return c.apply([]xmlstore.SpanPatch{{
			Start: pr.Source.Start, End: pr.Source.End,
			Replacement: []byte(open + children + `</a:tcPr>`), Desc: "expand tcPr borders",
		}}, op)
	}
	return c.replaceCellSection(doc, pr, cellBorderTags, children, cellSectionStopBorders, op)
}

// Fill 返回单元格 a:tcPr 中的显式纯色填充；无纯色填充返回 nil。
func (c *Cell) Fill() (*CellFillSpec, error) {
	doc, _, pr, err := c.locateTcPr()
	if err != nil {
		return nil, Annotate(err, "Cell.Fill")
	}
	if pr == nil {
		return nil, nil
	}
	sf := childOfKind(doc, pr, nsDrawingML, "solidFill", 0)
	if sf == nil {
		return nil, nil
	}
	color, ok := parseCellColor(doc, sf)
	if !ok {
		return nil, nil
	}
	return &CellFillSpec{Color: color}, nil
}

// SetFill 设置单元格显式纯色填充；nil 清除现有填充元素。
func (c *Cell) SetFill(spec *CellFillSpec) error {
	const op = "Cell.SetFill"
	children := ""
	if spec != nil {
		frag, err := solidFillXMLOp(op, spec.Color)
		if err != nil {
			return Annotate(err, op)
		}
		children = frag
	}
	doc, tc, pr, err := c.locateTcPr()
	if err != nil {
		return Annotate(err, op)
	}
	if pr == nil {
		if children == "" {
			return nil
		}
		p, err := insertCellTcPrPatch(doc, tc, `<a:tcPr>`+children+`</a:tcPr>`)
		if err != nil {
			return Annotate(err, op)
		}
		return c.apply([]xmlstore.SpanPatch{p}, op)
	}
	if pr.SelfClosing() {
		if children == "" {
			return nil
		}
		open, err := rewriteStartTag(pr, nil, nil, true)
		if err != nil {
			return Annotate(err, op)
		}
		return c.apply([]xmlstore.SpanPatch{{
			Start: pr.Source.Start, End: pr.Source.End,
			Replacement: []byte(open + children + `</a:tcPr>`), Desc: "expand tcPr fill",
		}}, op)
	}
	return c.replaceCellSection(doc, pr, cellFillTags, children, cellSectionStopFill, op)
}

// Margins 返回单元格 a:tcPr 的显式内边距；缺失属性为 0。
func (c *Cell) Margins() (CellMargins, error) {
	var out CellMargins
	_, _, pr, err := c.locateTcPr()
	if err != nil {
		return out, Annotate(err, "Cell.Margins")
	}
	if pr == nil {
		return out, nil
	}
	out.L = parseEMUAttr(pr, "marL")
	out.T = parseEMUAttr(pr, "marT")
	out.R = parseEMUAttr(pr, "marR")
	out.B = parseEMUAttr(pr, "marB")
	return out, nil
}

// SetMargins 设置单元格内边距；0 表示删除对应属性。
func (c *Cell) SetMargins(m CellMargins) error {
	const op = "Cell.SetMargins"
	for _, v := range []EMU{m.L, m.T, m.R, m.B} {
		if v < 0 {
			return &OperationError{Op: op, Message: "cell margin must be >= 0", Err: ErrInvalidArgument}
		}
	}
	var updates []tcPrAttr
	for _, x := range []struct {
		name string
		v    EMU
	}{{"marL", m.L}, {"marT", m.T}, {"marR", m.R}, {"marB", m.B}} {
		if x.v > 0 {
			updates = append(updates, tcPrAttr{x.name, strconv.FormatInt(int64(x.v), 10)})
		}
	}
	return c.setTcPrAttrs(updates, map[string]bool{"marL": true, "marT": true, "marR": true, "marB": true}, op)
}

// Anchor 返回单元格 a:tcPr@anchor；未设置返回空串。
func (c *Cell) Anchor() (string, error) {
	_, _, pr, err := c.locateTcPr()
	if err != nil {
		return "", Annotate(err, "Cell.Anchor")
	}
	if pr == nil {
		return "", nil
	}
	v, _ := pr.Attr("", "anchor")
	return v, nil
}

// SetAnchor 设置单元格锚点（t/ctr/b/just/dist）；空串删除属性。
func (c *Cell) SetAnchor(anchor string) error {
	const op = "Cell.SetAnchor"
	if anchor != "" {
		switch anchor {
		case "t", "ctr", "b", "just", "dist":
		default:
			return &OperationError{Op: op, Message: "invalid cell anchor " + strconv.Quote(anchor), Err: ErrInvalidArgument}
		}
	}
	var updates []tcPrAttr
	if anchor != "" {
		updates = append(updates, tcPrAttr{"anchor", anchor})
	}
	return c.setTcPrAttrs(updates, map[string]bool{"anchor": true}, op)
}

func (c *Cell) setTcPrAttrs(updates []tcPrAttr, drop map[string]bool, op string) error {
	doc, tc, pr, err := c.locateTcPr()
	if err != nil {
		return Annotate(err, op)
	}
	if pr == nil {
		if len(updates) == 0 {
			return nil
		}
		frag, err := buildTcPrAttrs(updates, true)
		if err != nil {
			return Annotate(err, op)
		}
		p, err := insertCellTcPrPatch(doc, tc, frag)
		if err != nil {
			return Annotate(err, op)
		}
		return c.apply([]xmlstore.SpanPatch{p}, op)
	}
	tag, err := rewriteStartTag(pr, updates, drop, false)
	if err != nil {
		return Annotate(err, op)
	}
	return c.apply([]xmlstore.SpanPatch{{
		Start: pr.Source.Start, End: pr.OpenEnd,
		Replacement: []byte(tag), Desc: "set tcPr attrs",
	}}, op)
}

func (c *Cell) locateTcPr() (*xmlstore.XMLDocument, *xmlstore.NodeRecord, *xmlstore.NodeRecord, error) {
	doc, tc, err := c.locate()
	if err != nil {
		return nil, nil, nil, err
	}
	return doc, tc, childOfKind(doc, tc, nsDrawingML, "tcPr", 0), nil
}

func insertCellTcPrPatch(doc *xmlstore.XMLDocument, tc *xmlstore.NodeRecord, frag string) (xmlstore.SpanPatch, error) {
	tx := childOfKind(doc, tc, nsDrawingML, "txBody", 0)
	if tx != nil {
		return xmlstore.InsertAfter(tx, []byte(frag))
	}
	ext := childOfKind(doc, tc, nsDrawingML, "extLst", 0)
	if ext != nil {
		return xmlstore.InsertBefore(ext, []byte(frag))
	}
	return xmlstore.AppendChild(tc, []byte(frag))
}

func (c *Cell) replaceCellSection(doc *xmlstore.XMLDocument, pr *xmlstore.NodeRecord, tags []string, desired string, stop func(string) bool, op string) error {
	var existing []*xmlstore.NodeRecord
	for _, tag := range tags {
		if n := childOfKind(doc, pr, nsDrawingML, tag, 0); n != nil {
			existing = append(existing, n)
		}
	}
	if desired == "" && len(existing) == 0 {
		return nil
	}
	var patches []xmlstore.SpanPatch
	if desired != "" {
		anchor := (*xmlstore.NodeRecord)(nil)
		if len(existing) > 0 {
			anchor = existing[0]
		} else {
			for _, cid := range pr.Children {
				cn := doc.Node(cid)
				if cn.Namespace == nsDrawingML && stop(cn.Local()) {
					anchor = cn
					break
				}
			}
		}
		var p xmlstore.SpanPatch
		var err error
		if anchor != nil {
			p, err = xmlstore.InsertBefore(anchor, []byte(desired))
		} else {
			p, err = xmlstore.AppendChild(pr, []byte(desired))
		}
		if err != nil {
			return Annotate(err, op)
		}
		patches = append(patches, p)
	}
	for _, n := range existing {
		patches = append(patches, xmlstore.SpanPatch{
			Start: n.Source.Start, End: n.Source.End, Desc: "remove tcPr " + n.Local(),
		})
	}
	return c.apply(patches, op)
}

func (c *Cell) apply(patches []xmlstore.SpanPatch, op string) error {
	if len(patches) == 0 {
		return nil
	}
	doc, _, err := c.locate()
	if err != nil {
		return Annotate(err, op)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(c.p, c.part, out); err != nil {
		return Annotate(err, op)
	}
	return nil
}

func cellSectionStopBorders(local string) bool {
	switch local {
	case "cell3D", "headers", "extLst":
		return true
	}
	for _, tag := range cellFillTags {
		if local == tag {
			return true
		}
	}
	return false
}

func cellSectionStopFill(local string) bool {
	return local == "headers" || local == "extLst"
}

func parseCellBorder(doc *xmlstore.XMLDocument, n *xmlstore.NodeRecord) BorderSpec {
	var out BorderSpec
	if v, ok := n.Attr("", "w"); ok {
		if w, err := strconv.ParseInt(v, 10, 64); err == nil {
			out.Width = EMU(w)
		}
	}
	if sf := childOfKind(doc, n, nsDrawingML, "solidFill", 0); sf != nil {
		out.Color, _ = parseCellColor(doc, sf)
	}
	if dash := childOfKind(doc, n, nsDrawingML, "prstDash", 0); dash != nil {
		out.Dash, _ = dash.Attr("", "val")
	}
	return out
}

func parseCellColor(doc *xmlstore.XMLDocument, fill *xmlstore.NodeRecord) (ColorSpec, bool) {
	if srgb := childOfKind(doc, fill, nsDrawingML, "srgbClr", 0); srgb != nil {
		v, _ := srgb.Attr("", "val")
		if v != "" {
			return ColorSpec{RGB: v}, true
		}
	}
	if scheme := childOfKind(doc, fill, nsDrawingML, "schemeClr", 0); scheme != nil {
		v, _ := scheme.Attr("", "val")
		if v != "" {
			return ColorSpec{Scheme: v}, true
		}
	}
	return ColorSpec{}, false
}

func parseEMUAttr(n *xmlstore.NodeRecord, local string) EMU {
	v, ok := n.Attr("", local)
	if !ok {
		return 0
	}
	x, err := strconv.ParseInt(v, 10, 64)
	if err != nil || x < 0 {
		return 0
	}
	return EMU(x)
}

func buildTcPrAttrs(updates []tcPrAttr, selfClosing bool) (string, error) {
	tag, err := rewriteStartTag(nil, updates, nil, !selfClosing)
	if err != nil {
		return "", err
	}
	return tag, nil
}

func rewriteStartTag(n *xmlstore.NodeRecord, updates []tcPrAttr, drop map[string]bool, forceOpen bool) (string, error) {
	set := make(map[string]string, len(updates))
	for _, u := range updates {
		set[u.name] = u.value
	}
	var sb []byte
	name := "a:tcPr"
	if n != nil {
		name = n.Name()
	}
	sb = append(sb, '<')
	sb = append(sb, name...)
	if n != nil {
		for _, a := range n.Attrs {
			local := a.Local()
			if drop != nil && drop[local] {
				continue
			}
			if _, ok := set[local]; ok {
				continue
			}
			esc, err := xmlstore.EscapeAttrValue(a.Value, '"')
			if err != nil {
				return "", err
			}
			sb = append(sb, ' ')
			sb = append(sb, a.RawName...)
			sb = append(sb, `="`...)
			sb = append(sb, esc...)
			sb = append(sb, '"')
		}
	}
	for _, u := range updates {
		esc, err := xmlstore.EscapeAttrValue(u.value, '"')
		if err != nil {
			return "", err
		}
		sb = append(sb, ' ')
		sb = append(sb, u.name...)
		sb = append(sb, `="`...)
		sb = append(sb, esc...)
		sb = append(sb, '"')
	}
	if (n == nil || n.SelfClosing()) && !forceOpen {
		sb = append(sb, '/', '>')
	} else {
		sb = append(sb, '>')
	}
	return string(sb), nil
}
