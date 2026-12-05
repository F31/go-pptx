package pptx

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/textutil"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// Stable: ShadowSpec 描述形状/图片的外阴影（a:outerShdw）写侧参数。
//
// Color 为空时默认黑色；Alpha 未设置时省略（不透明）。Align 为空时省略。
type ShadowSpec struct {
	// BlurRadius 是阴影模糊半径（EMU，>=0）。
	BlurRadius EMU
	// Distance 是阴影偏移距离（EMU，>=0）。
	Distance EMU
	// Direction 是阴影方向（1/60000 度）。
	Direction int64
	Color     ColorSpec
	Alpha     Optional[float64]
	// Align 是阴影对齐方式：tl/t/tr/l/ctr/r/bl/b/br；空串省略。
	Align string
}

// SetShadow 设置外阴影；保留 effectLst 内其它效果。
func (s *shapeNode) SetShadow(spec ShadowSpec) error {
	const op = "shape.SetShadow"
	frag, err := shadowXML(spec)
	if err != nil {
		return Annotate(err, op)
	}
	doc, el, err := s.locate()
	if err != nil {
		return Annotate(err, op)
	}
	sp := childOfKind(doc, el, nsPresentationML, "spPr", 0)
	if sp == nil || sp.SelfClosing() {
		return &OperationError{Op: op, Part: string(s.part), Message: "shape has no editable p:spPr", Err: ErrUnsupportedEdit}
	}
	var lst, dag *xmlstore.NodeRecord
	for _, cid := range sp.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML {
			continue
		}
		switch c.Local() {
		case "effectLst":
			lst = c
		case "effectDag":
			dag = c
		}
	}
	if dag != nil {
		return &OperationError{Op: op, Part: string(s.part), Message: "a:effectDag is not supported", Err: ErrUnsupportedEdit}
	}
	var patch xmlstore.SpanPatch
	if lst != nil {
		var b strings.Builder
		b.WriteString(`<a:effectLst>`)
		for _, cid := range lst.Children {
			c := doc.Node(cid)
			if c.Namespace == nsDrawingML && c.Local() == "outerShdw" {
				continue
			}
			b.WriteString(string(doc.Original()[c.Source.Start:c.Source.End]))
		}
		b.WriteString(frag)
		b.WriteString(`</a:effectLst>`)
		patch = xmlstore.SpanPatch{Start: lst.Source.Start, End: lst.Source.End, Replacement: []byte(b.String())}
	} else {
		var anchor *xmlstore.NodeRecord
		for _, cid := range sp.Children {
			c := doc.Node(cid)
			if c.Namespace == nsDrawingML {
				switch c.Local() {
				case "effectDag", "scene3d", "sp3d", "extLst":
					anchor = c
				}
			}
			if anchor != nil {
				break
			}
		}
		if anchor != nil {
			patch, err = xmlstore.InsertBefore(anchor, []byte(`<a:effectLst>`+frag+`</a:effectLst>`))
		} else {
			patch, err = xmlstore.AppendChild(sp, []byte(`<a:effectLst>`+frag+`</a:effectLst>`))
		}
		if err != nil {
			return Annotate(mapXMLError(err), op)
		}
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(s.p, s.part, out); err != nil {
		return Annotate(err, op)
	}
	return nil
}

// ClearShadow 删除外阴影；保留 effectLst 内其它效果。
func (s *shapeNode) ClearShadow() error {
	const op = "shape.ClearShadow"
	doc, el, err := s.locate()
	if err != nil {
		return Annotate(err, op)
	}
	sp := childOfKind(doc, el, nsPresentationML, "spPr", 0)
	if sp == nil {
		return nil
	}
	for _, cid := range sp.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML || c.Local() != "effectLst" {
			continue
		}
		for _, sid := range c.Children {
			sd := doc.Node(sid)
			if sd.Namespace == nsDrawingML && sd.Local() == "outerShdw" {
				p := textutil.RemoveElementPatch(doc, sd)
				out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{p})
				if err != nil {
					return Annotate(mapXMLError(err), op)
				}
				return Annotate(applySinglePartPatch(s.p, s.part, out), op)
			}
		}
	}
	return nil
}

func shadowXML(spec ShadowSpec) (string, error) {
	if spec.BlurRadius < 0 || spec.Distance < 0 {
		return "", &OperationError{Op: "ShadowSpec", Message: "blur/distance must be >= 0", Err: ErrInvalidArgument}
	}
	if spec.Alpha.Set && (spec.Alpha.Value < 0 || spec.Alpha.Value > 1) {
		return "", &OperationError{Op: "ShadowSpec", Message: "alpha must be in [0,1]", Err: ErrInvalidArgument}
	}
	if spec.Align != "" {
		switch spec.Align {
		case "tl", "t", "tr", "l", "ctr", "r", "bl", "b", "br":
		default:
			return "", &OperationError{Op: "ShadowSpec", Message: "invalid align " + strconv.Quote(spec.Align), Err: ErrInvalidArgument}
		}
	}
	attrs := ""
	if spec.BlurRadius > 0 {
		attrs += ` blurRad="` + intString64(int64(spec.BlurRadius)) + `"`
	}
	if spec.Distance > 0 {
		attrs += ` dist="` + intString64(int64(spec.Distance)) + `"`
	}
	if spec.Direction != 0 {
		attrs += ` dir="` + strconv.FormatInt(spec.Direction, 10) + `"`
	}
	if spec.Align != "" {
		attrs += ` algn="` + spec.Align + `"`
	}
	inner, err := colorChildXML(spec.Color, spec.Alpha)
	if err != nil {
		return "", err
	}
	return `<a:outerShdw` + attrs + `>` + inner + `</a:outerShdw>`, nil
}

func colorChildXML(c ColorSpec, alpha Optional[float64]) (string, error) {
	if c.RGB == "" && c.Scheme == "" {
		c = ColorSpec{RGB: "000000"}
	}
	if c.RGB != "" && c.Scheme != "" {
		return "", &OperationError{Op: "ShadowSpec", Message: "color must set either RGB or Scheme, not both", Err: ErrInvalidArgument}
	}
	if c.RGB != "" {
		rgb := strings.ToUpper(c.RGB)
		if !validHexRGB(rgb) {
			return "", &OperationError{Op: "ShadowSpec", Message: "invalid RGB color " + strconv.Quote(c.RGB), Err: ErrInvalidArgument}
		}
		return `<a:srgbClr val="` + rgb + `">` + alphaXML(alpha) + `</a:srgbClr>`, nil
	}
	if !validPresetName(c.Scheme) {
		return "", &OperationError{Op: "ShadowSpec", Message: "invalid scheme color " + strconv.Quote(c.Scheme), Err: ErrInvalidArgument}
	}
	return `<a:schemeClr val="` + c.Scheme + `">` + alphaXML(alpha) + `</a:schemeClr>`, nil
}

func alphaXML(alpha Optional[float64]) string {
	if !alpha.Set {
		return ""
	}
	return `<a:alpha val="` + strconv.Itoa(int(alpha.Value*100000+0.5)) + `"/>`
}
