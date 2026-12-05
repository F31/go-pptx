package pptx

import "github.com/F31/go-pptx/v2/internal/xmlstore"

// SetShapesFill 在单事务内为多个顶层形状设置同一填充。
//
// 所有 ID 必须存在于当前页面且形状可编辑 p:spPr；任一失败时不做任何写入。
// 重复 ID 只应用一次。空 ID 列表为 no-op（仍校验 spec）。
func (s *Slide) SetShapesFill(ids []ShapeID, spec FillSpec) error {
	const op = "Slide.SetShapesFill"
	frag, err := buildFillFragment("a", spec)
	if err != nil {
		return Annotate(err, op)
	}
	return s.setShapesSpPrChild(op, ids, frag, "fill")
}

// SetShapesLine 在单事务内为多个顶层形状设置同一条线。
//
// 语义与 SetShapesFill 一致：先验证全部目标，再一次性提交补丁。
func (s *Slide) SetShapesLine(ids []ShapeID, spec LineSpec) error {
	const op = "Slide.SetShapesLine"
	frag, err := buildLineFragment("a", spec)
	if err != nil {
		return Annotate(err, op)
	}
	return s.setShapesSpPrChild(op, ids, frag, "line")
}

func (s *Slide) setShapesSpPrChild(op string, ids []ShapeID, frag, family string) error {
	if err := s.alive(); err != nil {
		return Annotate(err, op)
	}
	if len(ids) == 0 {
		return nil
	}
	shapes, err := s.Shapes()
	if err != nil {
		return Annotate(err, op)
	}
	byID := make(map[ShapeID]Shape, len(shapes))
	for _, sh := range shapes {
		byID[sh.ID()] = sh
	}
	seen := make(map[ShapeID]bool, len(ids))
	var doc *xmlstore.XMLDocument
	var patches []xmlstore.SpanPatch
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		sh, ok := byID[id]
		if !ok {
			return &OperationError{Op: op, Part: string(s.part), Message: "shape id not found", Err: ErrNotFound}
		}
		node := batchShapeNode(sh)
		if node == nil {
			return &OperationError{Op: op, Part: string(s.part), Message: "unsupported shape type for batch style", Err: ErrUnsupportedEdit}
		}
		d, patch, err := node.spPrChildPatch(op, frag, family)
		if err != nil {
			return Annotate(err, op)
		}
		if doc == nil {
			doc = d
		} else if doc != d {
			return &OperationError{Op: op, Message: "batch target spans multiple parts", Err: ErrUnsupportedEdit}
		}
		patches = append(patches, patch)
	}
	if len(patches) == 0 || doc == nil {
		return nil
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

func batchShapeNode(sh Shape) *shapeNode {
	switch v := sh.(type) {
	case *AutoShape:
		return &v.shapeNode
	case *PictureShape:
		return &v.shapeNode
	case *ChartShape:
		return &v.shapeNode
	case *TableShape:
		return &v.shapeNode
	case *GroupShape:
		return &v.shapeNode
	case *OpaqueShape:
		return &v.shapeNode
	case *AudioShape:
		return &v.shapeNode
	case *VideoShape:
		return &v.shapeNode
	default:
		return nil
	}
}
