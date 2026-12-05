package pptx

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/textutil"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// GroupSpec 是把既有顶层形状组合为一个 p:grpSp 的写侧规格。
type GroupSpec struct {
	// ShapeIDs 是待组合的顶层形状 ID（按文档序写入组）。
	ShapeIDs []ShapeID
	Name     string
	AltText  string
}

type pickedShape struct {
	node   *xmlstore.NodeRecord
	bounds Rect
	raw    []byte
}

// AddGroup 把 ShapeIDs 指定的顶层形状组合为 p:grpSp，返回新组句柄。
// 组的 off/ext 为子形状世界 AABB，chOff/chExt 与 off/ext 相同，子坐标不变。
func (s *Slide) AddGroup(spec GroupSpec) (*GroupShape, error) {
	const op = "Slide.AddGroup"
	if err := s.alive(); err != nil {
		return nil, Annotate(err, op)
	}
	if len(spec.ShapeIDs) == 0 {
		return nil, &OperationError{Op: op, Message: "at least one shape is required", Err: ErrInvalidArgument}
	}
	doc, tree, err := s.slideTree()
	if err != nil {
		return nil, Annotate(err, op)
	}
	want := make(map[int64]bool, len(spec.ShapeIDs))
	for _, id := range spec.ShapeIDs {
		v := int64(id)
		if v <= 0 || want[v] {
			return nil, &OperationError{Op: op, Message: "shape IDs must be unique and positive", Err: ErrInvalidArgument}
		}
		want[v] = true
	}

	var pickedShapes []pickedShape
	for _, cid := range tree.Children {
		c := doc.Node(cid)
		if c == nil || c.Namespace != nsPresentationML || !isShapeElement(c.Local()) {
			continue
		}
		id, ok := shapeCNvPrID(doc, c)
		if !ok || !want[id] {
			continue
		}
		box, err := shapeWorldAABB(doc, c)
		if err != nil {
			return nil, Annotate(err, op)
		}
		pickedShapes = append(pickedShapes, pickedShape{node: c, bounds: box, raw: doc.Slice(c.Source)})
		delete(want, id)
	}
	if len(want) != 0 || len(pickedShapes) != len(spec.ShapeIDs) {
		return nil, &OperationError{Op: op, Message: "one or more shapes not found", Err: ErrNotFound}
	}
	box := pickedShapes[0].bounds
	for _, p := range pickedShapes[1:] {
		box = unionRect(box, p.bounds)
	}
	if box.W <= 0 || box.H <= 0 {
		return nil, &OperationError{Op: op, Message: "group bounds must have positive width/height", Err: ErrInvalidArgument}
	}

	id, err := s.p.allocShapeID()
	if err != nil {
		return nil, Annotate(err, op)
	}
	frag, err := buildGroupFragment(id, spec.Name, spec.AltText, box, pickedShapes)
	if err != nil {
		return nil, Annotate(err, op)
	}
	patches := make([]xmlstore.SpanPatch, 0, len(pickedShapes))
	first := pickedShapes[0].node
	patches = append(patches, xmlstore.SpanPatch{Start: first.Source.Start, End: first.Source.End, Replacement: []byte(frag)})
	for _, p := range pickedShapes[1:] {
		patches = append(patches, textutil.RemoveElementPatch(doc, p.node))
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		return nil, Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(s.p, s.part, out); err != nil {
		return nil, Annotate(err, op)
	}
	return s.groupHandleByID(id), nil
}

// Ungroup 把组内子形状按原 z-order 还原到组所在位置，并删除组元素。
func (g *GroupShape) Ungroup() error {
	const op = "GroupShape.Ungroup"
	doc, el, err := g.locate()
	if err != nil {
		return Annotate(err, op)
	}
	var sb strings.Builder
	for _, cid := range el.Children {
		c := doc.Node(cid)
		if c.Namespace != nsPresentationML {
			continue
		}
		switch c.Local() {
		case "nvGrpSpPr", "grpSpPr":
			continue
		}
		sb.Write(doc.Slice(c.Source))
	}
	patch := xmlstore.SpanPatch{Start: el.Source.Start, End: el.Source.End, Replacement: []byte(sb.String())}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(g.p, g.part, out); err != nil {
		return Annotate(err, op)
	}
	return nil
}

func buildGroupFragment(id int64, name, altText string, box Rect, children []pickedShape) (string, error) {
	if name == "" {
		name = "Group " + strconv.FormatInt(id, 10)
	}
	nv, err := xmlstore.EscapeAttrValue(name, '"')
	if err != nil {
		return "", &OperationError{Op: "AddGroup", Message: "invalid name", Err: mapXMLError(err)}
	}
	descr := ""
	if altText != "" {
		esc, err := xmlstore.EscapeAttrValue(altText, '"')
		if err != nil {
			return "", &OperationError{Op: "AddGroup", Message: "invalid alt text", Err: mapXMLError(err)}
		}
		descr = ` descr="` + esc + `"`
	}
	var sb strings.Builder
	sb.WriteString(`<p:grpSp><p:nvGrpSpPr><p:cNvPr id="`)
	sb.WriteString(strconv.FormatInt(id, 10))
	sb.WriteString(`" name="` + nv + `"` + descr + `/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>`)
	sb.WriteString(`<p:grpSpPr><a:xfrm><a:off x="` + strconv.FormatInt(int64(box.X), 10) + `" y="` + strconv.FormatInt(int64(box.Y), 10) + `"/>`)
	sb.WriteString(`<a:ext cx="` + strconv.FormatInt(int64(box.W), 10) + `" cy="` + strconv.FormatInt(int64(box.H), 10) + `"/>`)
	sb.WriteString(`<a:chOff x="` + strconv.FormatInt(int64(box.X), 10) + `" y="` + strconv.FormatInt(int64(box.Y), 10) + `"/>`)
	sb.WriteString(`<a:chExt cx="` + strconv.FormatInt(int64(box.W), 10) + `" cy="` + strconv.FormatInt(int64(box.H), 10) + `"/></a:xfrm></p:grpSpPr>`)
	for _, c := range children {
		sb.Write(c.raw)
	}
	sb.WriteString(`</p:grpSp>`)
	return sb.String(), nil
}

func shapeWorldAABB(doc *xmlstore.XMLDocument, el *xmlstore.NodeRecord) (Rect, error) {
	self, err := shapeXfrmOf(doc, el)
	if err != nil {
		return Rect{}, err
	}
	M, err := worldAffine(doc, el, self)
	if err != nil {
		return Rect{}, err
	}
	return shapeQuad(M, self.bounds()).aabb(), nil
}

func unionRect(a, b Rect) Rect {
	x, y := a.X, a.Y
	r, bt := a.Right(), a.Bottom()
	if b.X < x {
		x = b.X
	}
	if b.Y < y {
		y = b.Y
	}
	if b.Right() > r {
		r = b.Right()
	}
	if b.Bottom() > bt {
		bt = b.Bottom()
	}
	return Rect{X: x, Y: y, W: r - x, H: bt - y}
}

func (s *Slide) groupHandleByID(id int64) *GroupShape {
	doc, err := s.p.docOf(s.part)
	if err != nil {
		return &GroupShape{shapeNode: shapeNode{p: s.p, part: s.part}}
	}
	tree := firstSpTree(doc)
	if tree == nil {
		return &GroupShape{shapeNode: shapeNode{p: s.p, part: s.part}}
	}
	for _, cid := range tree.Children {
		c := doc.Node(cid)
		if c == nil || c.Namespace != nsPresentationML || c.Local() != "grpSp" {
			continue
		}
		if nid, ok := shapeCNvPrID(doc, c); ok && nid == id {
			return &GroupShape{shapeNode: shapeNode{p: s.p, part: s.part, path: recordPath(doc, c.ID), idHint: ShapeID(nid)}}
		}
	}
	return &GroupShape{shapeNode: shapeNode{p: s.p, part: s.part}}
}
