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
	frag, err := shadowXML(spec)
	if err != nil {
		return Annotate(err, "shape.SetShadow")
	}
	return Annotate(s.setEffect("outerShdw", frag), "shape.SetShadow")
}

// ClearShadow 删除外阴影；保留 effectLst 内其它效果。
func (s *shapeNode) ClearShadow() error {
	return Annotate(s.clearEffect("outerShdw"), "shape.ClearShadow")
}

// Stable: BlurSpec 描述 a:blur 写侧参数。
type BlurSpec struct {
	// Radius 是模糊半径（EMU，>=0）。
	Radius EMU
	// Grow 为 true 时写 grow="1"，允许模糊扩展到形状边界外。
	Grow bool
}

// SetBlur 设置模糊；保留 effectLst 内其它效果。
func (s *shapeNode) SetBlur(spec BlurSpec) error {
	frag, err := blurXML(spec)
	if err != nil {
		return Annotate(err, "shape.SetBlur")
	}
	return Annotate(s.setEffect("blur", frag), "shape.SetBlur")
}

// ClearBlur 删除模糊；保留 effectLst 内其它效果。
func (s *shapeNode) ClearBlur() error {
	return Annotate(s.clearEffect("blur"), "shape.ClearBlur")
}

// Stable: InnerShadowSpec 描述 a:innerShdw 写侧参数。
type InnerShadowSpec struct {
	BlurRadius EMU
	Distance   EMU
	Direction  int64
	Color      ColorSpec
	Alpha      Optional[float64]
}

// SetInnerShadow 设置内阴影；保留 effectLst 内其它效果。
func (s *shapeNode) SetInnerShadow(spec InnerShadowSpec) error {
	frag, err := innerShadowXML(spec)
	if err != nil {
		return Annotate(err, "shape.SetInnerShadow")
	}
	return Annotate(s.setEffect("innerShdw", frag), "shape.SetInnerShadow")
}

// ClearInnerShadow 删除内阴影；保留 effectLst 内其它效果。
func (s *shapeNode) ClearInnerShadow() error {
	return Annotate(s.clearEffect("innerShdw"), "shape.ClearInnerShadow")
}

// Stable: FillOverlaySpec 描述 a:fillOverlay 写侧参数。
type FillOverlaySpec struct {
	Color ColorSpec
	Alpha Optional[float64]
	// Blend 为空时省略；支持 over/mult/screen/darken/lighten。
	Blend string
}

// SetFillOverlay 设置填充覆盖；保留 effectLst 内其它效果。
func (s *shapeNode) SetFillOverlay(spec FillOverlaySpec) error {
	frag, err := fillOverlayXML(spec)
	if err != nil {
		return Annotate(err, "shape.SetFillOverlay")
	}
	return Annotate(s.setEffect("fillOverlay", frag), "shape.SetFillOverlay")
}

// ClearFillOverlay 删除填充覆盖；保留 effectLst 内其它效果。
func (s *shapeNode) ClearFillOverlay() error {
	return Annotate(s.clearEffect("fillOverlay"), "shape.ClearFillOverlay")
}

// Stable: GlowSpec 描述 a:glow 写侧参数。
type GlowSpec struct {
	// Radius 是发光半径（EMU，>=0）。
	Radius EMU
	Color  ColorSpec
	Alpha  Optional[float64]
}

// SetGlow 设置发光；保留 effectLst 内其它效果。
func (s *shapeNode) SetGlow(spec GlowSpec) error {
	frag, err := glowXML(spec)
	if err != nil {
		return Annotate(err, "shape.SetGlow")
	}
	return Annotate(s.setEffect("glow", frag), "shape.SetGlow")
}

// ClearGlow 删除发光；保留 effectLst 内其它效果。
func (s *shapeNode) ClearGlow() error {
	return Annotate(s.clearEffect("glow"), "shape.ClearGlow")
}

// Stable: SoftEdgeSpec 描述 a:softEdge 写侧参数。
type SoftEdgeSpec struct {
	// Radius 是柔边半径（EMU，>=0）。
	Radius EMU
}

// SetSoftEdge 设置柔边；保留 effectLst 内其它效果。
func (s *shapeNode) SetSoftEdge(spec SoftEdgeSpec) error {
	frag, err := softEdgeXML(spec)
	if err != nil {
		return Annotate(err, "shape.SetSoftEdge")
	}
	return Annotate(s.setEffect("softEdge", frag), "shape.SetSoftEdge")
}

// ClearSoftEdge 删除柔边；保留 effectLst 内其它效果。
func (s *shapeNode) ClearSoftEdge() error {
	return Annotate(s.clearEffect("softEdge"), "shape.ClearSoftEdge")
}

// Stable: ReflectionSpec 描述 a:reflection 写侧参数。
type ReflectionSpec struct {
	BlurRadius    EMU
	StartOpacity  Optional[float64]
	StartPosition Optional[float64]
	EndOpacity    Optional[float64]
	EndPosition   Optional[float64]
	Direction     int64
	FadeDirection int64
	Align         string
	RotWithShape  Optional[bool]
}

// SetReflection 设置倒影；保留 effectLst 内其它效果。
func (s *shapeNode) SetReflection(spec ReflectionSpec) error {
	frag, err := reflectionXML(spec)
	if err != nil {
		return Annotate(err, "shape.SetReflection")
	}
	return Annotate(s.setEffect("reflection", frag), "shape.SetReflection")
}

// ClearReflection 删除倒影；保留 effectLst 内其它效果。
func (s *shapeNode) ClearReflection() error {
	return Annotate(s.clearEffect("reflection"), "shape.ClearReflection")
}

func (s *shapeNode) setEffect(local, frag string) error {
	const op = "shape.SetEffect"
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
			if c.Namespace == nsDrawingML && c.Local() == local {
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
	return Annotate(applySinglePartPatch(s.p, s.part, out), op)
}

func (s *shapeNode) clearEffect(local string) error {
	const op = "shape.ClearEffect"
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
			if sd.Namespace == nsDrawingML && sd.Local() == local {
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

func blurXML(spec BlurSpec) (string, error) {
	if spec.Radius < 0 {
		return "", &OperationError{Op: "BlurSpec", Message: "radius must be >= 0", Err: ErrInvalidArgument}
	}
	attrs := ` rad="` + intString64(int64(spec.Radius)) + `"`
	if spec.Grow {
		attrs += ` grow="1"`
	}
	return `<a:blur` + attrs + `/>`, nil
}

func innerShadowXML(spec InnerShadowSpec) (string, error) {
	if spec.BlurRadius < 0 || spec.Distance < 0 {
		return "", &OperationError{Op: "InnerShadowSpec", Message: "blur/distance must be >= 0", Err: ErrInvalidArgument}
	}
	if spec.Alpha.Set && (spec.Alpha.Value < 0 || spec.Alpha.Value > 1) {
		return "", &OperationError{Op: "InnerShadowSpec", Message: "alpha must be in [0,1]", Err: ErrInvalidArgument}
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
	inner, err := colorChildXML(spec.Color, spec.Alpha)
	if err != nil {
		return "", err
	}
	return `<a:innerShdw` + attrs + `>` + inner + `</a:innerShdw>`, nil
}

func fillOverlayXML(spec FillOverlaySpec) (string, error) {
	if spec.Alpha.Set && (spec.Alpha.Value < 0 || spec.Alpha.Value > 1) {
		return "", &OperationError{Op: "FillOverlaySpec", Message: "alpha must be in [0,1]", Err: ErrInvalidArgument}
	}
	attrs := ""
	if spec.Blend != "" {
		switch spec.Blend {
		case "over", "mult", "screen", "darken", "lighten":
			attrs = ` blend="` + spec.Blend + `"`
		default:
			return "", &OperationError{Op: "FillOverlaySpec", Message: "invalid blend " + strconv.Quote(spec.Blend), Err: ErrInvalidArgument}
		}
	}
	inner, err := colorChildXML(spec.Color, spec.Alpha)
	if err != nil {
		return "", err
	}
	return `<a:fillOverlay` + attrs + `><a:solidFill>` + inner + `</a:solidFill></a:fillOverlay>`, nil
}

func glowXML(spec GlowSpec) (string, error) {
	if spec.Radius < 0 {
		return "", &OperationError{Op: "GlowSpec", Message: "radius must be >= 0", Err: ErrInvalidArgument}
	}
	if spec.Alpha.Set && (spec.Alpha.Value < 0 || spec.Alpha.Value > 1) {
		return "", &OperationError{Op: "GlowSpec", Message: "alpha must be in [0,1]", Err: ErrInvalidArgument}
	}
	inner, err := colorChildXML(spec.Color, spec.Alpha)
	if err != nil {
		return "", err
	}
	return `<a:glow rad="` + intString64(int64(spec.Radius)) + `">` + inner + `</a:glow>`, nil
}

func softEdgeXML(spec SoftEdgeSpec) (string, error) {
	if spec.Radius < 0 {
		return "", &OperationError{Op: "SoftEdgeSpec", Message: "radius must be >= 0", Err: ErrInvalidArgument}
	}
	return `<a:softEdge rad="` + intString64(int64(spec.Radius)) + `"/>`, nil
}

func reflectionXML(spec ReflectionSpec) (string, error) {
	if spec.BlurRadius < 0 {
		return "", &OperationError{Op: "ReflectionSpec", Message: "blur radius must be >= 0", Err: ErrInvalidArgument}
	}
	if spec.Align != "" {
		switch spec.Align {
		case "tl", "t", "tr", "l", "ctr", "r", "bl", "b", "br":
		default:
			return "", &OperationError{Op: "ReflectionSpec", Message: "invalid align " + strconv.Quote(spec.Align), Err: ErrInvalidArgument}
		}
	}
	attrs := ""
	if spec.BlurRadius > 0 {
		attrs += ` blurRad="` + intString64(int64(spec.BlurRadius)) + `"`
	}
	for _, f := range []struct {
		name string
		v    Optional[float64]
	}{{"stA", spec.StartOpacity}, {"stPos", spec.StartPosition}, {"endA", spec.EndOpacity}, {"endPos", spec.EndPosition}} {
		if !f.v.Set {
			continue
		}
		if f.v.Value < 0 || f.v.Value > 1 {
			return "", &OperationError{Op: "ReflectionSpec", Message: f.name + " must be in [0,1]", Err: ErrInvalidArgument}
		}
		attrs += ` ` + f.name + `="` + strconv.Itoa(int(f.v.Value*100000+0.5)) + `"`
	}
	if spec.Direction != 0 {
		attrs += ` dir="` + strconv.FormatInt(spec.Direction, 10) + `"`
	}
	if spec.FadeDirection != 0 {
		attrs += ` fadeDir="` + strconv.FormatInt(spec.FadeDirection, 10) + `"`
	}
	if spec.Align != "" {
		attrs += ` algn="` + spec.Align + `"`
	}
	if spec.RotWithShape.Set {
		attrs += ` rotWithShape="` + boolInt(spec.RotWithShape.Value) + `"`
	}
	return `<a:reflection` + attrs + `/>`, nil
}

func boolInt(v bool) string {
	if v {
		return "1"
	}
	return "0"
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
