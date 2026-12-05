package pptx

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

const (
	relOLEObject  = opc.RelTypePrefix + "oleObject"
	oleGraphicURI = "http://schemas.openxmlformats.org/presentationml/2006/ole"
)

// OLEObjectSpec 是嵌入 OLE 对象的写侧规格。Data 必须是目标 ProgID 可识别的
// 完整 OLE 复合文档（例如 .xls/.doc 原始字节）；Preview 是可选的预览图。
type OLEObjectSpec struct {
	Data []byte
	// LinkTarget 非空时创建链接 OLE（外部文件路径/URI），Data 必须为空。
	LinkTarget    string
	ProgID        string
	Name          string
	X, Y          int64
	Width, Height int64
	Preview       MediaSource
	AltText       string
	IsDecorative  bool
	// ShowAsIcon 写 p:oleObj@showAsIcon=1。
	ShowAsIcon bool
	// LinkManualUpdate 仅用于链接 OLE；true 时 updateAutomatic=0。
	LinkManualUpdate bool
}

// AddOLEObject 在页面追加一个嵌入 OLE 对象（p:graphicFrame + p:oleObj）。
func (s *Slide) AddOLEObject(ctx context.Context, spec OLEObjectSpec) (*OpaqueShape, error) {
	const op = "Slide.AddOLEObject"
	if ctx == nil {
		ctx = context.Background()
	}
	if err := s.alive(); err != nil {
		return nil, Annotate(err, op)
	}
	if (len(spec.Data) == 0) == (spec.LinkTarget == "") {
		return nil, &OperationError{Op: op, Message: "exactly one of Data or LinkTarget is required", Err: ErrInvalidArgument}
	}
	if spec.Width <= 0 || spec.Height <= 0 {
		return nil, &OperationError{Op: op, Message: "width/height must be > 0", Err: ErrInvalidArgument}
	}
	if spec.LinkManualUpdate && spec.LinkTarget == "" {
		return nil, &OperationError{Op: op, Message: "LinkManualUpdate requires LinkTarget", Err: ErrInvalidArgument}
	}
	if spec.ProgID == "" || !validProgID(spec.ProgID) {
		return nil, &OperationError{Op: op, Message: "invalid ProgID", Err: ErrInvalidArgument}
	}
	ext, ct := olePartInfo(spec.ProgID)
	name := spec.Name
	if name == "" {
		name = "Object"
	}
	doc, tree, err := s.slideTree()
	if err != nil {
		return nil, Annotate(err, op)
	}
	id, err := s.p.allocShapeID()
	if err != nil {
		return nil, Annotate(err, op)
	}
	var olePart opc.PartName
	if len(spec.Data) > 0 {
		olePart = opc.PartName(fmt.Sprintf("/ppt/embeddings/oleObject%d%s", nextPartSeq(s.p, "/ppt/embeddings/oleObject", ext), ext))
	}

	previewData := spec.Preview
	var previewBytes []byte
	if previewData != nil {
		previewBytes, err = readMedia(ctx, previewData)
		if err != nil {
			return nil, Annotate(err, op)
		}
	} else {
		previewBytes, err = base64.StdEncoding.DecodeString(defaultOLEPreviewPNG)
		if err != nil {
			return nil, Annotate(err, op)
		}
	}
	kind, err := probeImage(previewBytes, "")
	if err != nil {
		return nil, Annotate(err, op)
	}
	imgName, imgOp, err := s.p.planMedia(previewBytes, kind)
	if err != nil {
		return nil, Annotate(err, op)
	}
	imgRID, imgRelOp, err := relForMediaPlan(s.p, s.part, imgName)
	if err != nil {
		return nil, Annotate(err, op)
	}
	rels, err := relsXML(s.p, s.part)
	if err != nil {
		return nil, Annotate(err, op)
	}
	if imgRelOp != nil {
		rels = imgRelOp.Data()
	}
	oleRID := nextRID(rels)
	oleTarget, mode := "../embeddings/"+slideName(olePart), opc.TargetInternal
	if spec.LinkTarget != "" {
		oleTarget, mode = spec.LinkTarget, opc.TargetExternal
	}
	target, err := xmlstore.EscapeAttrValue(oleTarget, '"')
	if err != nil {
		return nil, Annotate(mapXMLError(err), op)
	}
	oleEntry := `<Relationship Id="` + oleRID + `" Type="` + relOLEObject + `" Target="` + target + `"`
	if mode == opc.TargetExternal {
		oleEntry += ` TargetMode="External"`
	}
	oleEntry += `/>`
	rels = insertRel(rels, oleEntry)
	frag, err := buildOLEFragment(id, name, spec, oleRID, imgRID)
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
	ops := []editplan.Operation{
		editplan.Patch(s.part, out),
		relsPlanOp(s.p, s.part, rels),
	}
	if len(spec.Data) > 0 {
		ops = append(ops, editplan.Add(olePart, spec.Data, ct))
	}
	if imgOp != nil {
		ops = append(ops, *imgOp)
	}
	if err := applyMultiPartPlan(s.p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return nil, Annotate(err, op)
	}
	return s.oleHandleByID(id), nil
}

func buildOLEFragment(id int64, name string, spec OLEObjectSpec, oleRID, imgRID string) (string, error) {
	esc, err := xmlstore.EscapeAttrValue(name, '"')
	if err != nil {
		return "", mapXMLError(err)
	}
	descr := ""
	if spec.IsDecorative {
		descr = ` decorative="1"`
	} else if spec.AltText != "" {
		d, err := xmlstore.EscapeAttrValue(spec.AltText, '"')
		if err != nil {
			return "", mapXMLError(err)
		}
		descr = ` descr="` + d + `"`
	}
	w := strconv.FormatInt(spec.Width, 10)
	h := strconv.FormatInt(spec.Height, 10)
	var sb strings.Builder
	sb.WriteString(`<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="` + strconv.FormatInt(id, 10) + `" name="` + esc + `"` + descr + `/>`)
	sb.WriteString(`<p:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr>`)
	sb.WriteString(`<p:xfrm><a:off x="` + strconv.FormatInt(spec.X, 10) + `" y="` + strconv.FormatInt(spec.Y, 10) + `"/>`)
	sb.WriteString(`<a:ext cx="` + w + `" cy="` + h + `"/></p:xfrm>`)
	sb.WriteString(`<a:graphic><a:graphicData uri="` + oleGraphicURI + `">`)
	sb.WriteString(`<p:oleObj r:id="` + oleRID + `" name="` + esc + `" progId="` + spec.ProgID + `" imgW="` + w + `" imgH="` + h + `"`)
	if spec.ShowAsIcon {
		sb.WriteString(` showAsIcon="1"`)
	}
	sb.WriteString(`>`)
	if spec.LinkTarget != "" {
		update := "1"
		if spec.LinkManualUpdate {
			update = "0"
		}
		sb.WriteString(`<p:link updateAutomatic="` + update + `"/>`)
	} else {
		sb.WriteString(`<p:embed/>`)
	}
	sb.WriteString(`<p:pic><p:nvPicPr><p:cNvPr id="0" name=""/><p:cNvPicPr/><p:nvPr/></p:nvPicPr>`)
	sb.WriteString(`<p:blipFill><a:blip r:embed="` + imgRID + `"/><a:stretch><a:fillRect/></a:stretch></p:blipFill>`)
	sb.WriteString(`<p:spPr><a:xfrm><a:off x="` + strconv.FormatInt(spec.X, 10) + `" y="` + strconv.FormatInt(spec.Y, 10) + `"/>`)
	sb.WriteString(`<a:ext cx="` + w + `" cy="` + h + `"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr></p:pic>`)
	sb.WriteString(`</p:oleObj></a:graphicData></a:graphic></p:graphicFrame>`)
	return sb.String(), nil
}

func olePartInfo(progID string) (string, string) {
	switch {
	case strings.HasPrefix(progID, "Excel.Sheet"):
		return ".xls", "application/vnd.ms-excel"
	case strings.HasPrefix(progID, "Word.Document"):
		return ".doc", "application/msword"
	case strings.HasPrefix(progID, "PowerPoint.Show"):
		return ".ppt", "application/vnd.ms-powerpoint"
	default:
		return ".bin", "application/vnd.openxmlformats-officedocument.oleObject"
	}
}

func validProgID(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func (s *Slide) oleHandleByID(id int64) *OpaqueShape {
	empty := &OpaqueShape{shapeNode: shapeNode{p: s.p, part: s.part}, kind: ShapeGraphicFrame}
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
		if c == nil || c.Namespace != nsPresentationML || c.Local() != "graphicFrame" {
			continue
		}
		if nid, ok := shapeCNvPrID(doc, c); ok && nid == id {
			return &OpaqueShape{shapeNode: shapeNode{p: s.p, part: s.part, path: recordPath(doc, c.ID), idHint: ShapeID(nid)}, kind: ShapeGraphicFrame}
		}
	}
	return empty
}

const defaultOLEPreviewPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
