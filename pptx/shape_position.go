package pptx

import (
	"errors"
	"strconv"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// SetShapePosition 将顶层形状移动到页面坐标 (x,y)，并重路由绑定到它的连接符。
// 只改变位置，不改变尺寸；连接符按矩形边界近似重新计算。
func (s *Slide) SetShapePosition(id ShapeID, x, y EMU) error {
	const op = "Slide.SetShapePosition"
	if err := s.alive(); err != nil {
		return Annotate(err, op)
	}
	doc, tree, err := s.slideTree()
	if err != nil {
		return Annotate(err, op)
	}
	el := connectorTargetNode(doc, tree, int64(id))
	if el == nil {
		return &OperationError{Op: op, Message: "shape not found", Err: ErrNotFound}
	}
	xf, err := shapeXfrmOf(doc, el)
	if err != nil {
		return Annotate(err, op)
	}
	xn := xfrmNode(doc, el)
	if xn == nil {
		return &OperationError{Op: op, Message: "shape has no transform", Err: ErrNotFound}
	}
	off := childOfKind(doc, xn, nsDrawingML, "off", 0)
	if off == nil {
		return &OperationError{Op: op, Message: "transform has no off", Err: ErrMalformedPackage}
	}
	xp, err := xmlstore.SetAttrValuePatch(doc, off, "", "x", strconv.FormatInt(int64(x), 10))
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	yp, err := xmlstore.SetAttrValuePatch(doc, off, "", "y", strconv.FormatInt(int64(y), 10))
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	moved := Rect{X: x, Y: y, W: xf.extCX, H: xf.extCY}
	patches := []xmlstore.SpanPatch{xp, yp}
	for _, cid := range tree.Children {
		c := doc.Node(cid)
		if c.Namespace != nsPresentationML || c.Local() != "cxnSp" {
			continue
		}
		startID, endID, startSite, endSite, ok := connectorBinding(doc, c)
		if !ok || (startID != int64(id) && endID != int64(id)) {
			continue
		}
		detect := connectorRouteOpts{startSite: startSite, endSite: endSite, useSites: true}
		siteRoute, err := connectorRoute(doc, tree, ShapeID(startID), ShapeID(endID), detect)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				continue
			}
			return Annotate(err, op)
		}
		opts := connectorRouteOpts{
			startSite: startSite, endSite: endSite,
			overrideID: id, override: moved,
		}
		if cur, err := shapeXfrmOf(doc, c); err == nil {
			opts.useSites = cur.offX == EMU(siteRoute.X) && cur.offY == EMU(siteRoute.Y) &&
				cur.extCX == EMU(siteRoute.W) && cur.extCY == EMU(siteRoute.H) &&
				cur.flipH == siteRoute.FlipH && cur.flipV == siteRoute.FlipV
		}
		route, err := connectorRoute(doc, tree, ShapeID(startID), ShapeID(endID), opts)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				continue
			}
			return Annotate(err, op)
		}
		cxnXfrm := xfrmNode(doc, c)
		if cxnXfrm == nil {
			continue
		}
		patches = append(patches, xmlstore.SpanPatch{
			Start:       cxnXfrm.Source.Start,
			End:         cxnXfrm.Source.End,
			Replacement: []byte(connectorXfrmXML(route.X, route.Y, route.W, route.H, route.FlipH, route.FlipV)),
		})
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(s.p, s.part, out); err != nil {
		return Annotate(err, op)
	}
	return nil
}

func connectorBinding(doc *xmlstore.XMLDocument, c *xmlstore.NodeRecord) (int64, int64, uint32, uint32, bool) {
	nv := childOfKind(doc, c, nsPresentationML, "nvCxnSpPr", 0)
	if nv == nil {
		return 0, 0, 0, 0, false
	}
	cNv := childOfKind(doc, nv, nsPresentationML, "cNvCxnSpPr", 0)
	if cNv == nil {
		return 0, 0, 0, 0, false
	}
	var startID, endID int64
	var startSite, endSite uint32
	if st := childOfKind(doc, cNv, nsDrawingML, "stCxn", 0); st != nil {
		v, _ := st.Attr("", "id")
		startID, _ = strconv.ParseInt(v, 10, 64)
		if s, ok := st.Attr("", "idx"); ok {
			n, _ := strconv.ParseUint(s, 10, 32)
			startSite = uint32(n)
		}
	}
	if en := childOfKind(doc, cNv, nsDrawingML, "endCxn", 0); en != nil {
		v, _ := en.Attr("", "id")
		endID, _ = strconv.ParseInt(v, 10, 64)
		if s, ok := en.Attr("", "idx"); ok {
			n, _ := strconv.ParseUint(s, 10, 32)
			endSite = uint32(n)
		}
	}
	return startID, endID, startSite, endSite, startID != 0 && endID != 0
}

func connectorXfrmXML(x, y, w, h int64, flipH, flipV bool) string {
	flip := ""
	if flipH {
		flip += ` flipH="1"`
	}
	if flipV {
		flip += ` flipV="1"`
	}
	return `<a:xfrm` + flip + `><a:off x="` + strconv.FormatInt(x, 10) + `" y="` + strconv.FormatInt(y, 10) +
		`"/><a:ext cx="` + strconv.FormatInt(w, 10) + `" cy="` + strconv.FormatInt(h, 10) + `"/></a:xfrm>`
}
