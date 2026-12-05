package pptx

import (
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// SetCropGeometry 用自定义路径裁剪图片（p:pic/p:spPr/a:custGeom）。
// 空 paths 重置为矩形（a:prstGeom prst="rect"）。路径复用 CustomShapeSpec
// 的校验与预算；未提供的路径宽高回退图片自身 a:xfrm ext。
func (p *PictureShape) SetCropGeometry(paths []GeomPath) error {
	const op = "PictureShape.SetCropGeometry"
	doc, el, err := p.locate()
	if err != nil {
		return Annotate(err, op)
	}
	sp := childOfKind(doc, el, nsPresentationML, "spPr", 0)
	if sp == nil {
		return &OperationError{Op: op, Part: string(p.part), Message: "picture has no p:spPr", Err: ErrMalformedPackage}
	}
	if sp.SelfClosing() {
		return &OperationError{Op: op, Part: string(p.part), Message: "p:spPr is self-closing", Err: ErrUnsupportedEdit}
	}
	geom := `<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`
	if len(paths) > 0 {
		xfrm, err := shapeXfrmOf(doc, el)
		if err != nil {
			return Annotate(err, op)
		}
		box := xfrm.bounds()
		geom, err = buildCustGeom(CustomShapeSpec{Width: int64(box.W), Height: int64(box.H), Paths: paths})
		if err != nil {
			return Annotate(err, op)
		}
	}
	var patch xmlstore.SpanPatch
	existing := childOfKind(doc, sp, nsDrawingML, "prstGeom", 0)
	if existing == nil {
		existing = childOfKind(doc, sp, nsDrawingML, "custGeom", 0)
	}
	if existing != nil {
		patch = xmlstore.SpanPatch{Start: existing.Source.Start, End: existing.Source.End, Replacement: []byte(geom)}
	} else if xfrm := childOfKind(doc, sp, nsDrawingML, "xfrm", 0); xfrm != nil {
		patch, err = xmlstore.InsertAfter(xfrm, []byte(geom))
		if err != nil {
			return Annotate(mapXMLError(err), op)
		}
	} else {
		var anchor *xmlstore.NodeRecord
		for _, cid := range sp.Children {
			c := doc.Node(cid)
			if c.Namespace == nsDrawingML && (c.Local() == "blipFill" || c.Local() == "ln" || c.Local() == "effectLst" || c.Local() == "extLst") {
				anchor = c
				break
			}
		}
		if anchor != nil {
			patch, err = xmlstore.InsertBefore(anchor, []byte(geom))
		} else {
			patch, err = xmlstore.AppendChild(sp, []byte(geom))
		}
		if err != nil {
			return Annotate(mapXMLError(err), op)
		}
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(p.p, p.part, out); err != nil {
		return Annotate(err, op)
	}
	return nil
}
