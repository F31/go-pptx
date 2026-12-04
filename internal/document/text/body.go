package text

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/document/model"
	"github.com/F31/go-pptx/v2/internal/errs"
	"github.com/F31/go-pptx/v2/internal/ooxmlns"
	"github.com/F31/go-pptx/v2/internal/textutil"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// BodyProps 描述 a:bodyPr 中可安全写入的子集（TEXT-03 R 档 + v2.2 创建侧）：
//   - Columns（numCol）：分栏数，>0；Columns=0 等价于"未设置"，删除
//     本地属性以恢复主题继承；
//   - Vertical（vert）：竖排方向；未设置取空串。合法取值见 VertAllowed；
//   - AnchorCenter（anchorCtr）：文本框内垂直居中（bool）；
//   - MarginLeft/Top/Right/Bottom（lIns/tIns/rIns/bIns）：内边距（EMU）；
//   - Anchor（anchor）：垂直锚点；合法取值见 AnchorAllowed；
//   - Wrap（wrap）：换行模式；square / none；
//   - AutoFit：noAutofit / normAutofit / spAutoFit 的受限映射
//     （none / shrink / shapeToText）。
//
// 所有字段都遵循"未提及属性 = 不动"语义；Set=true 且值为空串表示删除
// 本地属性/子元素。
type BodyProps struct {
	Columns      model.Optional[int]
	Vertical     model.Optional[string]
	AnchorCenter model.Optional[bool]
	MarginLeft   model.Optional[model.EMU]
	MarginTop    model.Optional[model.EMU]
	MarginRight  model.Optional[model.EMU]
	MarginBottom model.Optional[model.EMU]
	Anchor       model.Optional[string]
	Wrap         model.Optional[string]
	AutoFit      model.Optional[string]
}

// vertAllowed 是 vert 属性的合法取值（OOXML ST_TextVerticalType）。
var vertAllowed = map[string]bool{
	"":              true, // 空串用作"删除本地属性"
	"horz":          true,
	"vert":          true,
	"vert270":       true,
	"wordArtVert":   true,
	"eaVert":        true,
	"mongolianVert": true,
}

// VertAllowed 报告 vert 值是否在合法白名单内。
func VertAllowed(v string) bool { return vertAllowed[v] }

// anchorAllowed 是 anchor 属性的合法取值（ECMA ST_TextAnchoringType）。
var anchorAllowed = map[string]bool{
	"": true, "t": true, "ctr": true, "b": true, "just": true, "dist": true,
}

// AnchorAllowed 报告 anchor 值是否在合法白名单内。
func AnchorAllowed(v string) bool { return anchorAllowed[v] }

// wrapAllowed 是 wrap 属性的合法取值。
var wrapAllowed = map[string]bool{"": true, "square": true, "none": true}

// WrapAllowed 报告 wrap 值是否在合法白名单内。
func WrapAllowed(v string) bool { return wrapAllowed[v] }

// autofitAllowed 是创建/设置侧支持的自动适应子集。
var autofitAllowed = map[string]bool{"": true, "none": true, "shrink": true, "shapeToText": true}

// AutoFitAllowed 报告 autofit 值是否在支持子集内。
func AutoFitAllowed(v string) bool { return autofitAllowed[v] }

// BodyPropsAnySet 检查 BodyProps 是否含显式设置。
func BodyPropsAnySet(p BodyProps) bool {
	return p.Columns.Set || p.Vertical.Set || p.AnchorCenter.Set ||
		p.MarginLeft.Set || p.MarginTop.Set || p.MarginRight.Set || p.MarginBottom.Set ||
		p.Anchor.Set || p.Wrap.Set || p.AutoFit.Set
}

// ParseBodyProps 从 a:bodyPr 抽取已支持字段（全部以 Set=true 输出）。
func ParseBodyProps(doc *xmlstore.XMLDocument, bp *xmlstore.NodeRecord) BodyProps {
	var out BodyProps
	for i := range bp.Attrs {
		a := &bp.Attrs[i]
		if a.Namespace != "" {
			continue
		}
		switch a.RawName {
		case "numCol":
			out.Columns = model.Optional[int]{Value: int(xmlstore.IntAttr(a.Value)), Set: true}
		case "vert":
			out.Vertical = model.Optional[string]{Value: a.Value, Set: true}
		case "anchorCtr":
			out.AnchorCenter = model.Optional[bool]{Value: a.Value == "1" || a.Value == "true", Set: true}
		case "lIns":
			out.MarginLeft = model.Optional[model.EMU]{Value: model.EMU(xmlstore.IntAttr(a.Value)), Set: true}
		case "tIns":
			out.MarginTop = model.Optional[model.EMU]{Value: model.EMU(xmlstore.IntAttr(a.Value)), Set: true}
		case "rIns":
			out.MarginRight = model.Optional[model.EMU]{Value: model.EMU(xmlstore.IntAttr(a.Value)), Set: true}
		case "bIns":
			out.MarginBottom = model.Optional[model.EMU]{Value: model.EMU(xmlstore.IntAttr(a.Value)), Set: true}
		case "anchor":
			out.Anchor = model.Optional[string]{Value: a.Value, Set: true}
		case "wrap":
			out.Wrap = model.Optional[string]{Value: a.Value, Set: true}
		}
	}
	for _, cid := range bp.Children {
		c := doc.Node(cid)
		if c.Namespace != ooxmlns.DrawingML {
			continue
		}
		switch c.Local() {
		case "noAutofit":
			out.AutoFit = model.Optional[string]{Value: "none", Set: true}
		case "normAutofit":
			out.AutoFit = model.Optional[string]{Value: "shrink", Set: true}
		case "spAutoFit":
			out.AutoFit = model.Optional[string]{Value: "shapeToText", Set: true}
		}
	}
	return out
}

// ApplyBodyPropsPatch 计算对既有 bodyPr 的属性补丁集。
//
// Columns/Vertical/AnchorCenter 三个字段各自独立：
//   - Columns.Set：Columns.Value>0 写入/更新；Columns.Value<=0 删除
//   - Vertical.Set：Vertical.Value 非空写入/更新；空串删除
//   - AnchorCenter.Set：按 Value 写入/更新 true/false
func ApplyBodyPropsPatch(doc *xmlstore.XMLDocument, bp *xmlstore.NodeRecord, prefix string, p BodyProps) ([]xmlstore.SpanPatch, error) {
	if p.Vertical.Set && !VertAllowed(p.Vertical.Value) {
		return nil, &errs.OperationError{Op: "BodyProps", Message: "Vertical value not in whitelist: " + p.Vertical.Value, Err: errs.ErrInvalidArgument}
	}
	if p.Anchor.Set && !AnchorAllowed(p.Anchor.Value) {
		return nil, &errs.OperationError{Op: "BodyProps", Message: "Anchor value not in whitelist: " + p.Anchor.Value, Err: errs.ErrInvalidArgument}
	}
	if p.Wrap.Set && !WrapAllowed(p.Wrap.Value) {
		return nil, &errs.OperationError{Op: "BodyProps", Message: "Wrap value not in whitelist: " + p.Wrap.Value, Err: errs.ErrInvalidArgument}
	}
	if p.AutoFit.Set && !AutoFitAllowed(p.AutoFit.Value) {
		return nil, &errs.OperationError{Op: "BodyProps", Message: "AutoFit value not in whitelist: " + p.AutoFit.Value, Err: errs.ErrInvalidArgument}
	}
	var patches []xmlstore.SpanPatch
	// numCol
	if p.Columns.Set {
		if p.Columns.Value >= 1 {
			v := strconv.Itoa(p.Columns.Value)
			if pat, err := SetAttrPatch(bp, "numCol", v, prefix); err != nil {
				return nil, err
			} else if pat != nil {
				patches = append(patches, *pat)
			}
		} else {
			if pat := RemoveAttrIfExists(doc, bp, "numCol"); pat != nil {
				patches = append(patches, *pat)
			}
		}
	}
	// vert
	if p.Vertical.Set {
		if p.Vertical.Value != "" {
			if pat, err := SetAttrPatch(bp, "vert", p.Vertical.Value, prefix); err != nil {
				return nil, err
			} else if pat != nil {
				patches = append(patches, *pat)
			}
		} else {
			if pat := RemoveAttrIfExists(doc, bp, "vert"); pat != nil {
				patches = append(patches, *pat)
			}
		}
	}
	// anchorCtr
	if p.AnchorCenter.Set {
		v := "0"
		if p.AnchorCenter.Value {
			v = "1"
		}
		if pat, err := SetAttrPatch(bp, "anchorCtr", v, prefix); err != nil {
			return nil, err
		} else if pat != nil {
			patches = append(patches, *pat)
		}
	}
	for _, item := range []struct {
		set  model.Optional[model.EMU]
		name string
	}{
		{p.MarginLeft, "lIns"}, {p.MarginTop, "tIns"}, {p.MarginRight, "rIns"}, {p.MarginBottom, "bIns"},
	} {
		if !item.set.Set {
			continue
		}
		if item.set.Value < 0 {
			return nil, &errs.OperationError{Op: "BodyProps", Message: item.name + " must be >= 0", Err: errs.ErrInvalidArgument}
		}
		if pat, err := SetAttrPatch(bp, item.name, strconv.FormatInt(int64(item.set.Value), 10), prefix); err != nil {
			return nil, err
		} else if pat != nil {
			patches = append(patches, *pat)
		}
	}
	for _, item := range []struct {
		set  model.Optional[string]
		name string
	}{
		{p.Anchor, "anchor"}, {p.Wrap, "wrap"},
	} {
		if !item.set.Set {
			continue
		}
		if item.set.Value == "" {
			if pat := RemoveAttrIfExists(doc, bp, item.name); pat != nil {
				patches = append(patches, *pat)
			}
			continue
		}
		if pat, err := SetAttrPatch(bp, item.name, item.set.Value, prefix); err != nil {
			return nil, err
		} else if pat != nil {
			patches = append(patches, *pat)
		}
	}
	if p.AutoFit.Set {
		aps, err := applyAutoFitPatch(doc, bp, prefix, p.AutoFit.Value)
		if err != nil {
			return nil, err
		}
		patches = append(patches, aps...)
	}
	return patches, nil
}

// applyAutoFitPatch 写入/删除 bodyPr 的 autofit 子元素。
func applyAutoFitPatch(doc *xmlstore.XMLDocument, bp *xmlstore.NodeRecord, prefix, value string) ([]xmlstore.SpanPatch, error) {
	var existing *xmlstore.NodeRecord
	for _, cid := range bp.Children {
		c := doc.Node(cid)
		if c.Namespace != ooxmlns.DrawingML {
			continue
		}
		switch c.Local() {
		case "noAutofit", "normAutofit", "spAutoFit":
			if existing == nil {
				existing = c
			}
		}
	}
	if value == "" {
		if existing == nil {
			return nil, nil
		}
		return []xmlstore.SpanPatch{textutil.RemoveElementPatch(doc, existing)}, nil
	}
	frag, err := autoFitFragment(prefix, value)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return []xmlstore.SpanPatch{{Start: existing.Source.Start, End: existing.Source.End, Replacement: []byte(frag)}}, nil
	}
	if bp.SelfClosing() {
		end := bp.OpenEnd
		start := end - 2
		if start < 0 || string(doc.Original()[start:end]) != "/>" {
			return nil, &errs.OperationError{Op: "BodyProps", Message: "malformed self-closing bodyPr", Err: errs.ErrMalformedPackage}
		}
		repl := ">" + frag + "</" + prefix + ":bodyPr>"
		return []xmlstore.SpanPatch{{Start: start, End: end, Replacement: []byte(repl)}}, nil
	}
	for _, cid := range bp.Children {
		c := doc.Node(cid)
		if c.Namespace != ooxmlns.DrawingML {
			continue
		}
		switch c.Local() {
		case "scene3d", "sp3d", "flatTx", "extLst":
			p, err := xmlstore.InsertBefore(c, []byte(frag))
			if err != nil {
				return nil, err
			}
			return []xmlstore.SpanPatch{p}, nil
		}
	}
	p, err := xmlstore.AppendChild(bp, []byte(frag))
	if err != nil {
		return nil, err
	}
	return []xmlstore.SpanPatch{p}, nil
}

func autoFitFragment(prefix, value string) (string, error) {
	switch value {
	case "none":
		return "<" + prefix + ":noAutofit/>", nil
	case "shrink":
		return "<" + prefix + ":normAutofit/>", nil
	case "shapeToText":
		return "<" + prefix + ":spAutoFit/>", nil
	}
	return "", &errs.OperationError{Op: "BodyProps", Message: "unsupported autofit: " + value, Err: errs.ErrUnsupportedEdit}
}

// SetAttrPatch 在 n 上写入/更新属性值；返回 nil 表示值未变化。
//
// 自闭合元素（<foo …/>）的 OpenEnd 指向 '>' 之后；插入位置需取 '/'
// 之前（即 OpenEnd-2）；非自闭合元素 OpenEnd 指向 '>' 之后，插入位
// 置取 '>' 之前（OpenEnd-1）。
func SetAttrPatch(n *xmlstore.NodeRecord, name, value, _ string) (*xmlstore.SpanPatch, error) {
	for i := range n.Attrs {
		a := &n.Attrs[i]
		if a.Namespace == "" && a.RawName == name {
			if a.Value == value {
				return nil, nil
			}
			p := xmlstore.SpanPatch{Start: a.ValueStart, End: a.ValueEnd, Replacement: []byte(value)}
			return &p, nil
		}
	}
	pos := n.OpenEnd - 1
	if n.SelfClosing() {
		pos = n.OpenEnd - 2
	}
	repl := []byte(" " + name + `="` + value + `"`)
	p := xmlstore.SpanPatch{Start: pos, End: pos, Replacement: repl}
	return &p, nil
}

// RemoveAttrIfExists 删除指定本地属性；不存在返回 nil。
func RemoveAttrIfExists(doc *xmlstore.XMLDocument, n *xmlstore.NodeRecord, name string) *xmlstore.SpanPatch {
	for i := range n.Attrs {
		a := &n.Attrs[i]
		if a.Namespace == "" && a.RawName == name {
			sp := textutil.RemoveAttrPatch(doc, n, i)
			return &sp
		}
	}
	return nil
}

// BuildBodyPrFragment 构造完整 bodyPr 片段（自闭合或含 autofit 子元素）。
func BuildBodyPrFragment(prefix string, p BodyProps) (string, error) {
	if p.Vertical.Set && !VertAllowed(p.Vertical.Value) {
		return "", &errs.OperationError{Op: "BodyProps", Message: "Vertical value not in whitelist: " + p.Vertical.Value, Err: errs.ErrInvalidArgument}
	}
	if p.Anchor.Set && !AnchorAllowed(p.Anchor.Value) {
		return "", &errs.OperationError{Op: "BodyProps", Message: "Anchor value not in whitelist: " + p.Anchor.Value, Err: errs.ErrInvalidArgument}
	}
	if p.Wrap.Set && !WrapAllowed(p.Wrap.Value) {
		return "", &errs.OperationError{Op: "BodyProps", Message: "Wrap value not in whitelist: " + p.Wrap.Value, Err: errs.ErrInvalidArgument}
	}
	if p.AutoFit.Set && !AutoFitAllowed(p.AutoFit.Value) {
		return "", &errs.OperationError{Op: "BodyProps", Message: "AutoFit value not in whitelist: " + p.AutoFit.Value, Err: errs.ErrInvalidArgument}
	}
	var sb strings.Builder
	sb.WriteString("<" + prefix + ":bodyPr")
	if p.Columns.Set && p.Columns.Value >= 1 {
		sb.WriteString(` numCol="` + strconv.Itoa(p.Columns.Value) + `"`)
	}
	if p.Vertical.Set && p.Vertical.Value != "" {
		sb.WriteString(` vert="` + p.Vertical.Value + `"`)
	}
	if p.AnchorCenter.Set {
		v := "0"
		if p.AnchorCenter.Value {
			v = "1"
		}
		sb.WriteString(` anchorCtr="` + v + `"`)
	}
	for _, item := range []struct {
		set  model.Optional[model.EMU]
		name string
	}{
		{p.MarginLeft, "lIns"}, {p.MarginTop, "tIns"}, {p.MarginRight, "rIns"}, {p.MarginBottom, "bIns"},
	} {
		if !item.set.Set {
			continue
		}
		if item.set.Value < 0 {
			return "", &errs.OperationError{Op: "BodyProps", Message: item.name + " must be >= 0", Err: errs.ErrInvalidArgument}
		}
		sb.WriteString(" " + item.name + `="` + strconv.FormatInt(int64(item.set.Value), 10) + `"`)
	}
	for _, item := range []struct {
		set  model.Optional[string]
		name string
	}{{p.Anchor, "anchor"}, {p.Wrap, "wrap"}} {
		if item.set.Set && item.set.Value != "" {
			sb.WriteString(" " + item.name + `="` + item.set.Value + `"`)
		}
	}
	if !p.AutoFit.Set || p.AutoFit.Value == "" {
		sb.WriteString("/>")
		return sb.String(), nil
	}
	sb.WriteString(">")
	frag, err := autoFitFragment(prefix, p.AutoFit.Value)
	if err != nil {
		return "", err
	}
	sb.WriteString(frag)
	sb.WriteString("</" + prefix + ":bodyPr>")
	return sb.String(), nil
}

// NSPrefix 返回节点 QName 的前缀；缺省回落 "a"。
func NSPrefix(n *xmlstore.NodeRecord) string {
	if n.QName.Prefix != "" {
		return n.QName.Prefix
	}
	return "a"
}
