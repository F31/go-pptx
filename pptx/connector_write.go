package pptx

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// ConnectorSpec 是 p:cxnSp 连接符的写侧规格。
type ConnectorSpec struct {
	X, Y          int64
	Width, Height int64
	// Geometry 是连接符预设（line/straightConnector1/bentConnectorN/curvedConnectorN）；
	// 空值按 "line"。
	Geometry string
	Name     string
	// StartShapeID/EndShapeID 为 0 表示不绑定该侧。
	StartShapeID ShapeID
	StartSite    uint32
	EndShapeID   ShapeID
	EndSite      uint32
	// AutoRoute 为 true 时由 Start/End 形状的边界计算 X/Y/Width/Height 与翻转。
	// 要求 StartShapeID 与 EndShapeID 均非 0；忽略传入的几何框。
	AutoRoute bool
	// UseSites 让 AutoRoute 按 StartSite/EndSite 精确锚定（支持 rect/roundRect/ellipse）；
	// 未知预设或未设置时回退到边界锚定。
	UseSites bool
	// Line 为 nil 时写 1pt 黑色实线。
	Line         *LineSpec
	AltText      string
	IsDecorative bool
}

var connectorGeometries = map[string]bool{
	"line": true, "straightConnector1": true,
	"bentConnector2": true, "bentConnector3": true, "bentConnector4": true, "bentConnector5": true,
	"curvedConnector2": true, "curvedConnector3": true, "curvedConnector4": true, "curvedConnector5": true,
}

// AddConnector 在页面追加连接符（z-order 最上层），返回 ShapeConnector 句柄。
func (s *Slide) AddConnector(spec ConnectorSpec) (*OpaqueShape, error) {
	const op = "Slide.AddConnector"
	if err := s.alive(); err != nil {
		return nil, Annotate(err, op)
	}
	if spec.AutoRoute {
		if spec.StartShapeID == 0 || spec.EndShapeID == 0 {
			return nil, &OperationError{Op: op, Message: "AutoRoute requires both endpoint shapes", Err: ErrInvalidArgument}
		}
	} else {
		if spec.UseSites {
			return nil, &OperationError{Op: op, Message: "UseSites requires AutoRoute", Err: ErrInvalidArgument}
		}
		if spec.Width < 0 || spec.Height < 0 || (spec.Width == 0 && spec.Height == 0) {
			return nil, &OperationError{Op: op, Message: "connector width/height must be non-negative and not both zero", Err: ErrInvalidArgument}
		}
	}
	geom := spec.Geometry
	if geom == "" {
		geom = "line"
	}
	if !connectorGeometries[geom] {
		return nil, &OperationError{Op: op, Message: "unsupported connector geometry " + geom, Err: ErrInvalidArgument}
	}
	line := spec.Line
	if line == nil {
		line = &LineSpec{Width: 12700, Fill: &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "000000"}}}
	}
	doc, tree, err := s.slideTree()
	if err != nil {
		return nil, Annotate(err, op)
	}
	for _, id := range []ShapeID{spec.StartShapeID, spec.EndShapeID} {
		if id == 0 {
			continue
		}
		if connectorTargetNode(doc, tree, int64(id)) == nil {
			return nil, &OperationError{Op: op, Message: "connector target shape not found", Err: ErrNotFound}
		}
	}
	flipH, flipV := false, false
	if spec.AutoRoute {
		opts := connectorRouteOpts{startSite: spec.StartSite, endSite: spec.EndSite, useSites: spec.UseSites}
		route, err := connectorRoute(doc, tree, spec.StartShapeID, spec.EndShapeID, opts)
		if err != nil {
			return nil, Annotate(err, op)
		}
		spec.X, spec.Y, spec.Width, spec.Height = route.X, route.Y, route.W, route.H
		flipH, flipV = route.FlipH, route.FlipV
	}
	id, err := s.p.allocShapeID()
	if err != nil {
		return nil, Annotate(err, op)
	}
	frag, err := buildConnectorFragment(id, spec, geom, *line, flipH, flipV)
	if err != nil {
		return nil, Annotate(err, op)
	}
	ap, err := xmlstore.AppendChild(tree, []byte(frag))
	if err != nil {
		return nil, Annotate(mapXMLError(err), op)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{ap})
	if err != nil {
		return nil, Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(s.p, s.part, out); err != nil {
		return nil, Annotate(err, op)
	}
	return s.connectorHandleByID(id), nil
}

func buildConnectorFragment(id int64, spec ConnectorSpec, geom string, line LineSpec, flipH, flipV bool) (string, error) {
	name := spec.Name
	if name == "" {
		name = "Connector " + strconv.FormatInt(id, 10)
	}
	nv, err := xmlstore.EscapeAttrValue(name, '"')
	if err != nil {
		return "", &OperationError{Op: "AddConnector", Message: "invalid name", Err: mapXMLError(err)}
	}
	descr := ""
	if spec.IsDecorative {
		descr = ` decorative="1"`
	} else if spec.AltText != "" {
		esc, err := xmlstore.EscapeAttrValue(spec.AltText, '"')
		if err != nil {
			return "", &OperationError{Op: "AddConnector", Message: "invalid alt text", Err: mapXMLError(err)}
		}
		descr = ` descr="` + esc + `"`
	}
	ln, err := buildLineFragment("a", line)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString(`<p:cxnSp><p:nvCxnSpPr><p:cNvPr id="` + strconv.FormatInt(id, 10) + `" name="` + nv + `"` + descr + `/>`)
	sb.WriteString(buildConnectorBinding(spec))
	flip := ""
	if flipH {
		flip += ` flipH="1"`
	}
	if flipV {
		flip += ` flipV="1"`
	}
	sb.WriteString(`<p:nvPr/></p:nvCxnSpPr><p:spPr><a:xfrm` + flip + `><a:off x="` + strconv.FormatInt(spec.X, 10) + `" y="` + strconv.FormatInt(spec.Y, 10) + `"/>`)
	sb.WriteString(`<a:ext cx="` + strconv.FormatInt(spec.Width, 10) + `" cy="` + strconv.FormatInt(spec.Height, 10) + `"/></a:xfrm>`)
	sb.WriteString(`<a:prstGeom prst="` + geom + `"><a:avLst/></a:prstGeom>`)
	sb.WriteString(ln)
	sb.WriteString(`</p:spPr></p:cxnSp>`)
	return sb.String(), nil
}

func connectorTargetNode(doc *xmlstore.XMLDocument, tree *xmlstore.NodeRecord, id int64) *xmlstore.NodeRecord {
	for _, cid := range tree.Children {
		c := doc.Node(cid)
		if c == nil || c.Namespace != nsPresentationML || !isShapeElement(c.Local()) {
			continue
		}
		if nid, ok := shapeCNvPrID(doc, c); ok && nid == id {
			return c
		}
	}
	return nil
}

func buildConnectorBinding(spec ConnectorSpec) string {
	if spec.StartShapeID == 0 && spec.EndShapeID == 0 {
		return `<p:cNvCxnSpPr/>`
	}
	var sb strings.Builder
	sb.WriteString(`<p:cNvCxnSpPr>`)
	if spec.StartShapeID != 0 {
		sb.WriteString(`<a:stCxn id="` + strconv.FormatInt(int64(spec.StartShapeID), 10) + `" idx="` + strconv.FormatUint(uint64(spec.StartSite), 10) + `"/>`)
	}
	if spec.EndShapeID != 0 {
		sb.WriteString(`<a:endCxn id="` + strconv.FormatInt(int64(spec.EndShapeID), 10) + `" idx="` + strconv.FormatUint(uint64(spec.EndSite), 10) + `"/>`)
	}
	sb.WriteString(`</p:cNvCxnSpPr>`)
	return sb.String()
}

func (s *Slide) connectorHandleByID(id int64) *OpaqueShape {
	empty := &OpaqueShape{shapeNode: shapeNode{p: s.p, part: s.part}, kind: ShapeConnector}
	doc, err := s.p.docOf(s.part)
	if err != nil {
		return empty
	}
	tree := firstSpTree(doc)
	if tree == nil {
		return empty
	}
	for _, cid := range tree.Children {
		c := doc.Node(cid)
		if c == nil || c.Namespace != nsPresentationML || c.Local() != "cxnSp" {
			continue
		}
		if nid, ok := shapeCNvPrID(doc, c); ok && nid == id {
			return &OpaqueShape{shapeNode: shapeNode{p: s.p, part: s.part, path: recordPath(doc, c.ID), idHint: ShapeID(nid)}, kind: ShapeConnector}
		}
	}
	return empty
}
