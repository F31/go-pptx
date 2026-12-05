package pptx

import "github.com/F31/go-pptx/v2/internal/xmlstore"

// SetGeometry 把自选图形几何改为预置几何（a:prstGeom）。
//
// 已有 a:prstGeom 时只替换 @prst，保留 a:avLst 调整值；已有 a:custGeom
// 时整体替换为预置几何。preset 与创建侧一样按安全 token 校验，不做
// 180+ 预设名白名单。
func (a *AutoShape) SetGeometry(preset string) error {
	const op = "AutoShape.SetGeometry"
	if !validPresetName(preset) {
		return &OperationError{Op: op, Message: "geometry must be a non-empty preset name", Err: ErrInvalidArgument}
	}
	doc, el, err := a.locate()
	if err != nil {
		return Annotate(err, op)
	}
	sp := childOfKind(doc, el, nsPresentationML, "spPr", 0)
	if sp == nil || sp.SelfClosing() {
		return &OperationError{Op: op, Part: string(a.part), Message: "shape has no editable p:spPr", Err: ErrUnsupportedEdit}
	}
	esc, err := xmlstore.EscapeAttrValue(preset, '"')
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	frag := `<a:prstGeom prst="` + esc + `"><a:avLst/></a:prstGeom>`
	prst := childOfKind(doc, sp, nsDrawingML, "prstGeom", 0)
	if prst != nil {
		if _, ok := prst.Attr("", "prst"); ok {
			p, err := xmlstore.SetAttrValuePatch(doc, prst, "", "prst", preset)
			if err != nil {
				return Annotate(mapXMLError(err), op)
			}
			return a.applyGeometryPatch(p, op)
		}
		return a.applyGeometryPatch(xmlstore.SpanPatch{
			Start: prst.Source.Start, End: prst.Source.End,
			Replacement: []byte(frag), Desc: "replace prstGeom",
		}, op)
	}
	if cust := childOfKind(doc, sp, nsDrawingML, "custGeom", 0); cust != nil {
		return a.applyGeometryPatch(xmlstore.SpanPatch{
			Start: cust.Source.Start, End: cust.Source.End,
			Replacement: []byte(frag), Desc: "replace custGeom with prstGeom",
		}, op)
	}
	var anchor *xmlstore.NodeRecord
	for _, cid := range sp.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML {
			continue
		}
		switch c.Local() {
		case "noFill", "solidFill", "gradFill", "pattFill", "blipFill", "grpFill", "ln", "effectLst", "effectDag", "scene3d", "sp3d", "extLst":
			anchor = c
		}
		if anchor != nil {
			break
		}
	}
	var p xmlstore.SpanPatch
	if anchor != nil {
		p, err = xmlstore.InsertBefore(anchor, []byte(frag))
	} else {
		p, err = xmlstore.AppendChild(sp, []byte(frag))
	}
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	return a.applyGeometryPatch(p, op)
}

func (a *AutoShape) applyGeometryPatch(p xmlstore.SpanPatch, op string) error {
	doc, _, err := a.locate()
	if err != nil {
		return Annotate(err, op)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{p})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(a.p, a.part, out); err != nil {
		return Annotate(err, op)
	}
	return nil
}
