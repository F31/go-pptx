package pptx

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// 本文件实现 IMAGE-01 的图片形状（方案 §8/§20.2 图片子集）：
//
//   - PNG/JPEG 添加（Slide.AddPicture）与替换（PictureShape.ReplaceImage）；
//   - 四种放置模式（PictureFitMode）：原尺寸（96 dpi 换算 EMU）、拉伸、
//     保持比例（Contain）、裁剪填充（Cover，经 a:srcRect 表达，不重采样）；
//   - 默认保留源媒体字节（不隐式重采样），SVG/EMF/WMF 等未支持（明确报错）；
//   - 媒体暂存与共享引用保护：内容哈希去重限定为已确认安全的图片类型；
//     替换时旧媒体仅在其不再被任何关系引用时删除，绝不破坏共享引用。
//
// 无障碍元数据（§8.1）：PictureSpec 携带 AltText/IsDecorative；IsDecorative
// 写入 p:cNvPr@decorative（规范装饰标记），AltText 写入 @descr；两者语义
// 不同，不用空 descr 代替装饰性声明。读写实现与 AutoShape 共用
// shapes.go 的通用形状句柄基元（shapeNode）。

// emuPerPixel96 是 96 dpi 下 1 像素的 EMU 值（914400/96）。
const emuPerPixel96 = int64(9525)

// PictureFitMode 决定图片放入给定框的几何策略（首版不重采样）。
type PictureFitMode int

const (
	// FitOriginalSize 按像素原尺寸（96 dpi）放置；忽略 Width/Height。
	FitOriginalSize PictureFitMode = iota
	// FitStretch 拉伸至 Width×Height（允许变形，同 PowerPoint 拉伸图片）。
	FitStretch
	// FitContain 在 Width×Height 框内保持宽高比完整容纳（不裁剪），
	// 图形按比例缩小并居中于给定框。
	FitContain
	// FitCover 裁剪填充：源图等比放大覆盖 Width×Height 框后居中裁剪
	// 超出部分（a:srcRect），画面不变形。
	FitCover
)

func (m PictureFitMode) String() string {
	switch m {
	case FitOriginalSize:
		return "FitOriginalSize"
	case FitStretch:
		return "FitStretch"
	case FitContain:
		return "FitContain"
	case FitCover:
		return "FitCover"
	}
	return fmt.Sprintf("PictureFitMode(%d)", int(m))
}

// Crop 是显式矩形裁剪（千分比 0..100000；四向之和须小于 100000）。
type Crop struct {
	Left, Top, Right, Bottom int32
}

// PictureSpec 描述新增图片（单位：EMU；1 in = 914400，1 pt = 12700）。
// 位置 (X,Y) 是 spTree 内左上角；Width/Height 对 FitStretch/FitContain/
// FitCover 必需（>0），FitOriginalSize 忽略。零值 Fit 视为 FitOriginalSize。
// Crop 非 nil 时写显式 a:srcRect；与 FitCover 互斥。
type PictureSpec struct {
	X, Y         int64
	Width        int64
	Height       int64
	Fit          PictureFitMode
	Crop         *Crop
	AltText      string
	IsDecorative bool
}

// pictureGeometry 计算放置几何与裁剪。
// 返回 offX/offY/extCx/extCy（EMU）与 srcRect 片段（空串表示无裁剪）。
func pictureGeometry(kind imageKind, spec PictureSpec) (int64, int64, int64, int64, string, error) {
	if kind.Width <= 0 || kind.Hgt <= 0 {
		return 0, 0, 0, 0, "", &OperationError{
			Op: "AddPicture", Message: "image has invalid zero dimension", Err: ErrInvalidArgument,
		}
	}
	wE := int64(kind.Width) * emuPerPixel96
	hE := int64(kind.Hgt) * emuPerPixel96
	needWH := func() error {
		if spec.Width <= 0 || spec.Height <= 0 {
			return &OperationError{
				Op:      "AddPicture",
				Message: fmt.Sprintf("PictureSpec.Width/Height required for fit %s", spec.Fit),
				Err:     ErrInvalidArgument,
			}
		}
		return nil
	}
	if spec.Crop != nil && spec.Fit == FitCover {
		return 0, 0, 0, 0, "", &OperationError{Op: "AddPicture", Message: "Crop is mutually exclusive with FitCover", Err: ErrInvalidArgument}
	}
	explicit, err := cropFragment(spec.Crop)
	if err != nil {
		return 0, 0, 0, 0, "", err
	}
	switch spec.Fit {
	case FitOriginalSize:
		return spec.X, spec.Y, wE, hE, explicit, nil
	case FitStretch:
		if err := needWH(); err != nil {
			return 0, 0, 0, 0, "", err
		}
		return spec.X, spec.Y, spec.Width, spec.Height, explicit, nil
	case FitContain:
		if err := needWH(); err != nil {
			return 0, 0, 0, 0, "", err
		}
		s := math.Min(float64(spec.Width)/float64(wE), float64(spec.Height)/float64(hE))
		cx := int64(math.Round(float64(wE) * s))
		cy := int64(math.Round(float64(hE) * s))
		ox := spec.X + (spec.Width-cx)/2
		oy := spec.Y + (spec.Height-cy)/2
		return ox, oy, cx, cy, explicit, nil
	case FitCover:
		if err := needWH(); err != nil {
			return 0, 0, 0, 0, "", err
		}
		s := math.Max(float64(spec.Width)/float64(wE), float64(spec.Height)/float64(hE))
		rw := float64(spec.Width) / s // 显示所需源区宽度（EMU）
		rh := float64(spec.Height) / s
		fl := (float64(wE) - rw) / (2 * float64(wE))
		ft := (float64(hE) - rh) / (2 * float64(hE))
		src := srcRectFragment(fl, ft)
		return spec.X, spec.Y, spec.Width, spec.Height, src, nil
	}
	return 0, 0, 0, 0, "", &OperationError{
		Op: "AddPicture", Message: "unknown fit mode " + spec.Fit.String(), Err: ErrInvalidArgument,
	}
}

// cropFragment 生成显式四向 a:srcRect；nil 返回空串。
func cropFragment(c *Crop) (string, error) {
	if c == nil {
		return "", nil
	}
	if c.Left < 0 || c.Top < 0 || c.Right < 0 || c.Bottom < 0 ||
		c.Left+c.Right >= 100000 || c.Top+c.Bottom >= 100000 {
		return "", &OperationError{Op: "AddPicture", Message: "crop must be non-negative and leave a visible area", Err: ErrInvalidArgument}
	}
	return srcRectValues(c.Left, c.Top, c.Right, c.Bottom), nil
}

// srcRectFragment 生成 FitCover 的对称裁剪片段（左/上，右/下相同）。
func srcRectFragment(l, t float64) string {
	pct := func(v float64) int32 {
		if v < 0 {
			return 0
		}
		return int32(math.Round(v * 100000))
	}
	pl, pt := pct(l), pct(t)
	if pl == 0 && pt == 0 {
		return ""
	}
	return srcRectValues(pl, pt, pl, pt)
}

func srcRectValues(l, t, r, b int32) string {
	return `<a:srcRect l="` + strconv.FormatInt(int64(l), 10) +
		`" t="` + strconv.FormatInt(int64(t), 10) +
		`" r="` + strconv.FormatInt(int64(r), 10) +
		`" b="` + strconv.FormatInt(int64(b), 10) + `"/>`
}

func intString64(v int64) string { return strconv.FormatInt(v, 10) }

// ---------- PictureShape ----------

// Stable: PictureShape 是页面图片（p:pic）的读侧句柄，类比 TextFrame/
// Paragraph/TextRun 同级别核心入口型。0 公开字段（shapeNode 嵌入）；
// 句柄失效语义由 shapeNode + STALE-GUARD 锁定。v1.x 内承诺：
//
//   - 类型签名不变；不新增/重命名/移除公开方法
//   - 现有方法签名与返回类型不变（Kind / SetAltText / SetDecorative /
//     ReplaceImage 等；Stable 段里列举的方法名必须与真实声明一致，
//     此前列出的 SetPictureFit / PictureFit / PictureSource 从未存在）
//   - 仅允许追加新方法
//   - 句柄身份语义不变
//   - 实现 Shape 接口
type PictureShape struct {
	shapeNode
}

// Kind 返回形状类别（恒为 ShapePicture）。
func (s *PictureShape) Kind() ShapeKind { return ShapePicture }

// SetAltText 设置替代文本；同时清除装饰性标记（二者语义互斥，§8.1）。
// text 为空清除 @descr。
func (s *PictureShape) SetAltText(text string) error {
	return s.setAltText("PictureShape.SetAltText", text)
}

// SetDecorative 设置装饰性标记；为 true 时清除替代文本（§8.1），
// false 时仅清除标记、保留既有 @descr。
func (s *PictureShape) SetDecorative(decorative bool) error {
	return s.setDecorative("PictureShape.SetDecorative", decorative)
}

// ---------- AddPicture ----------

// AddPicture 读取 src（PNG/JPEG），按 spec 放置并返回图片句柄。
//
// 媒体字节在返回前被完整读取与校验（暂存），后续源文件变化不影响
// 保存；内容经 SHA-256 去重：与包内既有同类型图片字节相同时复用既有
// 媒体 Part，不产生重复资源。图片追加到 spTree 末尾（最上层 z-order）。
// AltText/IsDecorative 语义见 §8.1。
func (s *Slide) AddPicture(ctx context.Context, src MediaSource, spec PictureSpec) (*PictureShape, error) {
	if err := s.alive(); err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}
	data, err := readMedia(ctx, src)
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}
	kind, err := probeImage(data, src.DeclaredType())
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}
	ox, oy, cx, cy, srcRect, err := pictureGeometry(kind, spec)
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}

	p := s.p
	doc, tree, err := s.slideTree()
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}
	id, err := s.p.allocShapeID()
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}

	// 媒体去重/规划 + 关系分配（同事务内与 slide XML 一并提交）。
	mediaName, mediaOp, err := p.planMedia(data, kind)
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}
	rid, relOp, err := relForMediaPlan(p, s.part, mediaName)
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}

	frag, err := buildPicFragment(id, ox, oy, cx, cy, rid, srcRect, spec.AltText, spec.IsDecorative)
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}
	ap, err := xmlstore.AppendChild(tree, []byte(frag))
	if err != nil {
		return nil, Annotate(mapXMLError(err), "Slide.AddPicture")
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{ap})
	if err != nil {
		return nil, Annotate(mapXMLError(err), "Slide.AddPicture")
	}
	ops := make([]editplan.Operation, 0, 3)
	if mediaOp != nil {
		ops = append(ops, *mediaOp)
	}
	if relOp != nil {
		ops = append(ops, *relOp)
	}
	ops = append(ops, editplan.Patch(s.part, out))
	if err := applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return nil, Annotate(err, "Slide.AddPicture")
	}
	return s.lastPicHandle(), nil
}

// slideTree 定位页面 spTree（首个 p:spTree）。
func (s *Slide) slideTree() (*xmlstore.XMLDocument, *xmlstore.NodeRecord, error) {
	doc, err := s.p.docOf(s.part)
	if err != nil {
		return nil, nil, err
	}
	ids := doc.Elements(nsPresentationML, "spTree")
	if len(ids) == 0 {
		return nil, nil, &OperationError{
			Op: "slide", Part: string(s.part),
			Message: "slide has no p:spTree", Err: ErrMalformedPackage,
		}
	}
	return doc, doc.Node(ids[0]), nil
}

// scanMaxShapeIDInTree 递归扫描 spTree 内所有 cNvPr@id，返回最大值
// （不含 +1；无 id 时返回 0）。供 Presentation.seedShapeIDAlloc 初始化
// 单调分配器上界使用。V2.0.2 起形状 id 由 Presentation.allocShapeID 单调
// 分配，本函数仅用于 seed，不再参与每次 Add* 的分配。
func scanMaxShapeIDInTree(doc *xmlstore.XMLDocument, tree *xmlstore.NodeRecord) int64 {
	maxID := int64(0)
	var walk func(n *xmlstore.NodeRecord)
	walk = func(n *xmlstore.NodeRecord) {
		if n.Namespace == nsPresentationML && n.Local() == "cNvPr" {
			if v, ok := n.Attr("", "id"); ok {
				if id, err := strconv.ParseInt(v, 10, 64); err == nil && id > maxID {
					maxID = id
				}
			}
		}
		for _, cid := range n.Children {
			walk(doc.Node(cid))
		}
	}
	if tree != nil {
		walk(tree)
	}
	return maxID
}

// buildPicFragment 构造 p:pic 片段（blipFill + 可选 srcRect + spPr 矩形）。
func buildPicFragment(id, ox, oy, cx, cy int64, rid, srcRect, altText string, decorative bool) (string, error) {
	var sb strings.Builder
	sb.WriteString(`<p:pic><p:nvPicPr><p:cNvPr id="`)
	sb.WriteString(intString64(id))
	sb.WriteString(`" name="Picture `)
	sb.WriteString(intString64(id))
	sb.WriteString(`"`)
	if decorative {
		sb.WriteString(` decorative="1"`)
	} else if altText != "" {
		esc, err := xmlstore.EscapeAttrValue(altText, '"')
		if err != nil {
			return "", Annotate(mapXMLError(err), "AddPicture")
		}
		sb.WriteString(` descr="`)
		sb.WriteString(esc)
		sb.WriteString(`"`)
	}
	sb.WriteString(`/><p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr><p:nvPr/></p:nvPicPr>`)
	sb.WriteString(`<p:blipFill>`)
	sb.WriteString(srcRect)
	sb.WriteString(`<a:blip r:embed="`)
	sb.WriteString(rid)
	sb.WriteString(`"/><a:stretch><a:fillRect/></a:stretch></p:blipFill>`)
	sb.WriteString(`<p:spPr><a:xfrm><a:off x="`)
	sb.WriteString(intString64(ox))
	sb.WriteString(`" y="`)
	sb.WriteString(intString64(oy))
	sb.WriteString(`"/><a:ext cx="`)
	sb.WriteString(intString64(cx))
	sb.WriteString(`" cy="`)
	sb.WriteString(intString64(cy))
	sb.WriteString(`"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr></p:pic>`)
	return sb.String(), nil
}

// lastPicHandle 在提交后定位 spTree 末尾 p:pic 并返回句柄。
func (s *Slide) lastPicHandle() *PictureShape {
	doc, err := s.p.docOf(s.part)
	if err != nil {
		return &PictureShape{shapeNode: shapeNode{p: s.p, part: s.part}}
	}
	for _, tid := range doc.Elements(nsPresentationML, "spTree") {
		tree := doc.Node(tid)
		for i := len(tree.Children) - 1; i >= 0; i-- {
			c := doc.Node(tree.Children[i])
			if c.Namespace == nsPresentationML && c.Local() == "pic" {
				return &PictureShape{shapeNode: shapeNode{p: s.p, part: s.part, path: recordPath(doc, c.ID), idHint: shapeNodeIDFromRecord(doc, c.ID)}}
			}
		}
	}
	return &PictureShape{shapeNode: shapeNode{p: s.p, part: s.part}}
}

// ---------- ReplaceImage（共享引用保护） ----------

// ReplaceImage 替换本图片引用的源媒体（保留当前形状几何与裁剪/替代
// 文本等属性，不改变 p:pic 结构）。
//
// 共享引用保护：新内容与旧内容相同时为 no-op；否则经内容哈希去重
// 复用既有媒体 Part（或新增）；旧媒体仅在替换后不再被任何关系引用时
// 才删除，绝不破坏其它形状的共享引用。裁剪（a:srcRect）在替换时清除
// ——换图后按当前框拉伸，避免旧裁剪比例作用于新图。
func (s *PictureShape) ReplaceImage(ctx context.Context, src MediaSource) error {
	doc, pic, err := s.locate()
	if err != nil {
		return Annotate(err, "PictureShape.ReplaceImage")
	}
	blip := picBlipOf(doc, pic)
	if blip == nil {
		return &OperationError{
			Op: "PictureShape.ReplaceImage", Part: string(s.part),
			Message: "p:pic has no a:blip with r:embed", Err: ErrUnsupportedEdit,
		}
	}
	oldRID, ok := blip.Attr(nsOfficeDocument, "embed")
	if !ok || oldRID == "" {
		return &OperationError{
			Op: "PictureShape.ReplaceImage", Part: string(s.part),
			Message: "p:pic has no r:embed", Err: ErrUnsupportedEdit,
		}
	}
	oldPart, ok := s.p.mediaTargetOf(s.part, oldRID)
	if !ok {
		return &OperationError{
			Op: "PictureShape.ReplaceImage", Part: string(s.part),
			Message: "r:embed " + oldRID + " has no internal image relationship",
			Err:     ErrNotFound,
		}
	}

	data, err := readMedia(ctx, src)
	if err != nil {
		return Annotate(err, "PictureShape.ReplaceImage")
	}
	kind, err := probeImage(data, src.DeclaredType())
	if err != nil {
		return Annotate(err, "PictureShape.ReplaceImage")
	}
	sum := sha256.Sum256(data)
	// 内容未变：no-op（含声明类型一致但字节相同）。
	if oldBytes, e := s.p.partBytes(oldPart); e == nil && sha256.Sum256(oldBytes) == sum {
		return nil
	}

	p := s.p
	newPart, mediaOp, err := p.planMedia(data, kind)
	if err != nil {
		return Annotate(err, "PictureShape.ReplaceImage")
	}
	if newPart == oldPart {
		return nil // 去重命中自身（内容相同）——已由上行 no-op 覆盖，防御。
	}

	// 关系变更基于同一份已提交关系流计算，合并为一次补丁：
	//   新目标 rId（已有同类型同目标关系则复用）与旧 rId 移除互不覆盖。
	relBase, err := relsXML(p, s.part)
	if err != nil {
		return Annotate(err, "PictureShape.ReplaceImage")
	}
	relsOut := relBase
	newRID := ""
	if cur, ok, err := p.relsOf(s.part); err != nil {
		return Annotate(err, "PictureShape.ReplaceImage")
	} else if ok {
		for _, rel := range cur {
			if rel.Mode == opc.TargetInternal && rel.Type == relImage && rel.TargetPart == newPart {
				newRID = rel.ID
				break
			}
		}
	}
	if newRID == "" {
		rid := nextRID(relsOut)
		relsOut = insertRel(relsOut,
			`<Relationship Id="`+rid+`" Type="`+relImage+`" Target="../media/`+slideName(newPart)+`"/>`)
		newRID = rid
	}

	// 旧关系清理：本页内该 rId 无其它使用者才移除对应关系条目。
	oldRelRemoved := false
	if newRID != oldRID && countBlipsEmbed(doc, oldRID, blip.ID) == 0 {
		prev := relsOut
		relsOut = removeRelEntry(relsOut, oldRID)
		oldRelRemoved = !bytes.Equal(relsOut, prev)
	}
	ops := make([]editplan.Operation, 0, 4)
	if mediaOp != nil {
		ops = append(ops, *mediaOp)
	}
	if !bytes.Equal(relsOut, relBase) {
		ops = append(ops, relsPlanOp(p, s.part, relsOut))
	}
	// 旧媒体删除：仅当关系条目被移除且全局归零（保守口径：关系条目仍
	// 指向即保留，不解析未知 Part 的消费方，绝不破坏共享引用）。
	if oldRelRemoved && p.mediaTargetRefs(oldPart) == 1 {
		ops = append(ops, editplan.Delete(oldPart))
	}

	// blip r:embed → newRID；清除旧裁剪（换图按当前框拉伸，见方法注释）。
	embedPatch, err := xmlstore.SetAttrValuePatch(doc, blip, nsOfficeDocument, "embed", newRID)
	if err != nil {
		return Annotate(mapXMLError(err), "PictureShape.ReplaceImage")
	}
	var extra []xmlstore.SpanPatch
	if sr := picSrcRectOf(doc, pic); sr != nil {
		extra = append(extra, xmlstore.SpanPatch{
			Start: sr.Source.Start, End: sr.Source.End, Replacement: []byte(""),
		})
	}
	all := append([]xmlstore.SpanPatch{embedPatch}, extra...)
	out, err := xmlstore.ApplyPatches(doc.Original(), all)
	if err != nil {
		return Annotate(mapXMLError(err), "PictureShape.ReplaceImage")
	}
	ops = append(ops, editplan.Patch(s.part, out))
	if err := applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return Annotate(err, "PictureShape.ReplaceImage")
	}
	return nil
}

// picBlipOf 返回图片填充中的 a:blip（首个）。
func picBlipOf(doc *xmlstore.XMLDocument, pic *xmlstore.NodeRecord) *xmlstore.NodeRecord {
	fill := childOfKind(doc, pic, nsPresentationML, "blipFill", 0)
	if fill == nil {
		return nil
	}
	return childOfKind(doc, fill, nsDrawingML, "blip", 0)
}

// picSrcRectOf 返回图片填充中的 a:srcRect（首个）。
func picSrcRectOf(doc *xmlstore.XMLDocument, pic *xmlstore.NodeRecord) *xmlstore.NodeRecord {
	fill := childOfKind(doc, pic, nsPresentationML, "blipFill", 0)
	if fill == nil {
		return nil
	}
	return childOfKind(doc, fill, nsDrawingML, "srcRect", 0)
}

// countBlipsEmbed 统计整个页面中 r:embed==rid 的 blip 数量；skipID 排除
// 指定节点（当前正被替换的 pic）。
func countBlipsEmbed(doc *xmlstore.XMLDocument, rid string, skipID xmlstore.NodeID) int {
	cnt := 0
	var walk func(nd *xmlstore.NodeRecord)
	walk = func(nd *xmlstore.NodeRecord) {
		if nd.Namespace == nsDrawingML && nd.Local() == "blip" {
			if v, ok := nd.Attr(nsOfficeDocument, "embed"); ok && v == rid && nd.ID != skipID {
				cnt++
			}
		}
		for _, cid := range nd.Children {
			walk(doc.Node(cid))
		}
	}
	for _, tid := range doc.Elements(nsPresentationML, "spTree") {
		walk(doc.Node(tid))
	}
	return cnt
}

// mediaTargetOf 返回 Part 关系流中 rid 指向的内部目标。
func (p *Presentation) mediaTargetOf(part opc.PartName, rid string) (opc.PartName, bool) {
	rels, ok, err := p.relsOf(part)
	if err != nil || !ok {
		return "", false
	}
	for _, rel := range rels {
		if rel.ID == rid && rel.Mode == opc.TargetInternal {
			return rel.TargetPart, true
		}
	}
	return "", false
}

// mediaTargetRefs 统计整个文档中指向 target 的内部关系条目数（含新增
// Part 的关系流；已删除 Part 排除）。保守口径：只要还有关系条目指向
// 媒体就不删除——不解析未知/二进制 Part 的消费方，避免破坏共享引用。
func (p *Presentation) mediaTargetRefs(target opc.PartName) int {
	count := 0
	seen := map[opc.PartName]bool{}
	consider := func(name opc.PartName) {
		if seen[name] || strings.HasSuffix(string(name), ".rels") {
			return
		}
		seen[name] = true
		if p.deletedParts[name] {
			return
		}
		rels, ok, err := p.relsOf(name)
		if err != nil || !ok {
			return
		}
		for _, rel := range rels {
			if rel.Mode == opc.TargetInternal && rel.TargetPart == target {
				count++
			}
		}
	}
	for _, name := range p.pk.PartNames() {
		consider(name)
	}
	for name := range p.addedParts {
		consider(name)
	}
	return count
}

// removeRelEntry 删除关系流中 Id==id 的 Relationship 元素（规范中关系
// 为空元素；取 <Relationship .../> 文本块）。找不到返回原样。
func removeRelEntry(rels []byte, id string) []byte {
	s := string(rels)
	needle := `Id="` + id + `"`
	i := strings.Index(s, needle)
	if i < 0 {
		return rels
	}
	start := strings.LastIndex(s[:i], "<Relationship")
	if start < 0 {
		return rels
	}
	end := strings.Index(s[start:], ">")
	if end < 0 {
		return rels
	}
	end += start + 1
	if end < start || end > len(s) {
		return rels
	}
	return []byte(s[:start] + s[end:])
}

// ---------- 媒体暂存与去重 ----------

func (p *Presentation) planMedia(data []byte, kind imageKind) (opc.PartName, *editplan.Operation, error) {
	sum := sha256.Sum256(data)
	if name, ok := p.findExistingMedia(sum, kind.CT); ok {
		return name, nil, nil
	}
	name := p.newMediaName(kind.Ext)
	op := editplan.Add(name, data, kind.CT)
	return name, &op, nil
}

// mediaHash 返回媒体 Part 内容的 SHA-256；结果按 revision 缓存（见
// Presentation.mediaHashes）。读取失败返回 ok=false（调用方跳过该候选）。
//
// 缓存必要性：去重查找是"新数据 vs 每个已存在媒体"，旧实现每次都对每个候选
// partBytes + SHA-256 —— 第 N 次插图要重读并重哈希 N 个媒体（O(N²)）。媒体字节
// 在同一次 revision 内不变，故缓存安全。
func (p *Presentation) mediaHash(name opc.PartName) (sum [32]byte, ok bool) {
	if h, cached := p.mediaHashes[name]; cached {
		return h, true
	}
	b, err := p.partBytes(name)
	if err != nil {
		return [32]byte{}, false
	}
	h := sha256.Sum256(b)
	if p.mediaHashes == nil { // 防御：非构造器路径（如测试直接构造）下惰性初始化
		p.mediaHashes = make(map[opc.PartName][32]byte)
	}
	p.mediaHashes[name] = h
	return h, true
}

// findExistingMedia 在包内与已提交新增 Part 中查找同哈希同类型媒体。
func (p *Presentation) findExistingMedia(sum [32]byte, ct string) (opc.PartName, bool) {
	for _, name := range p.pk.PartNames() {
		s := string(name)
		if !strings.HasPrefix(s, "/ppt/media/") {
			continue
		}
		if c, ok := p.pk.ContentType(name); !ok || !imageTypeEqual(c, ct) {
			continue
		}
		if h, ok := p.mediaHash(name); ok && h == sum {
			return name, true
		}
	}
	for _, name := range p.sortedAddedPartNames() {
		ap := p.addedParts[name]
		s := string(name)
		if !strings.HasPrefix(s, "/ppt/media/") {
			continue
		}
		if !imageTypeEqual(ap.ContentType, ct) {
			continue
		}
		if h, ok := p.mediaHash(name); ok && h == sum {
			return name, true
		}
	}
	return "", false
}

// newMediaName 分配下一个 /ppt/media/imageN.ext（序号跨扩展全局递增，
// 避免 image1.png/image1.jpg 并存冲突）。需同时避开包内与已提交新增名。
func (p *Presentation) newMediaName(ext string) opc.PartName {
	max := 0
	consider := func(name opc.PartName) {
		s := string(name)
		const prefix = "/ppt/media/image"
		if !strings.HasPrefix(s, prefix) {
			return
		}
		rest := s[len(prefix):]
		digits := 0
		for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
			digits++
		}
		if digits == 0 {
			return
		}
		if n, err := strconv.Atoi(rest[:digits]); err == nil && n > max {
			max = n
		}
	}
	for _, name := range p.pk.PartNames() {
		consider(name)
	}
	for name := range p.addedParts {
		consider(name)
	}
	return opc.PartName("/ppt/media/image" + strconv.Itoa(max+1) + "." + ext)
}

func relForMediaPlan(p *Presentation, slide, media opc.PartName) (string, *editplan.Operation, error) {
	rels, ok, err := p.relsOf(slide)
	if err != nil {
		return "", nil, err
	}
	if ok {
		for _, rel := range rels {
			if rel.Mode == opc.TargetInternal && rel.Type == relImage && rel.TargetPart == media {
				return rel.ID, nil, nil
			}
		}
	}
	xml, err := relsXML(p, slide)
	if err != nil {
		return "", nil, err
	}
	rid := nextRID(xml)
	entry := `<Relationship Id="` + rid + `" Type="` + relImage +
		`" Target="../media/` + slideName(media) + `"/>`
	updated := insertRel(xml, entry)
	op := relsPlanOp(p, slide, updated)
	return rid, &op, nil
}
