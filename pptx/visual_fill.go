package pptx

import (
	"math"
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// MaxGradientStops 是单个渐变（含线条/背景）允许的最大色标数。
const MaxGradientStops = 64

// GradientStopSpec 是写侧渐变色标（位置 0..100000，alpha 0..1）。
type GradientStopSpec struct {
	Position int32
	Color    ColorSpec
	Alpha    Optional[float64]
}

// GradientSpec 是写侧渐变配置。Kind 为空时按 linear；linear 使用 Angle
// （1/60000 度）与 Scaled；path 使用 PathType（shape/rect/circle）与
// PathLeft/Right/Top/Bottom（千分比 0..100000）。
type GradientSpec struct {
	Kind                string
	Angle               int64
	Scaled              Optional[bool]
	PathType            string
	PathLeft, PathRight int32
	PathTop, PathBottom int32
	Stops               []GradientStopSpec
}

// FillSpec 是形状/线条填充写侧子集：none / solid / linear|path gradient。
// 不支持 pattern 与图片填充；pattern/blip/grp 返回 ErrUnsupportedEdit。
//
// Stable: 字段集在 v2.3 后保持稳定；仅允许追加新字段。
type FillSpec struct {
	Kind     FillKind
	Color    ColorSpec
	Alpha    Optional[float64]
	Gradient *GradientSpec
}

// DashStopSpec 是自定义虚线的一段（d 与 sp 均为 1/1000 线宽的整数）。
type DashStopSpec struct {
	D, Sp int32
}

// LineSpec 是线条写侧子集。Fill 为 nil 表示不写线条填充；HeadEnd/TailEnd
// 为 nil 表示不写箭头；CustomDash 非空时优先于 Dash。
//
// Stable: 字段集在 v2.3 后保持稳定；仅允许追加新字段。
type LineSpec struct {
	NoLine     bool
	Width      EMU
	Fill       *FillSpec
	Dash       string
	CustomDash []DashStopSpec
	Cap        string
	Join       string
	MiterLimit int32
	HeadEnd    *LineEnd
	TailEnd    *LineEnd
}

var presetDashAllowed = map[string]bool{
	"solid": true, "dot": true, "dash": true, "lgDash": true, "dashDot": true,
	"lgDashDot": true, "lgDashDotDot": true, "sysDash": true, "sysDot": true,
	"sysDashDot": true, "sysDashDotDot": true,
}

func validateFillSpec(spec FillSpec) error {
	if spec.Kind != FillNone && spec.Kind != FillSolid && spec.Kind != FillGradient {
		return &OperationError{Op: "SetFill", Message: "unsupported fill kind", Err: ErrUnsupportedEdit}
	}
	if spec.Alpha.Set && (spec.Alpha.Value < 0 || spec.Alpha.Value > 1) {
		return &OperationError{Op: "SetFill", Message: "alpha must be in [0,1]", Err: ErrInvalidArgument}
	}
	if spec.Kind == FillSolid && !spec.Color.Valid() {
		return &OperationError{Op: "SetFill", Message: "solid fill requires Color", Err: ErrInvalidArgument}
	}
	if spec.Kind == FillGradient {
		g := spec.Gradient
		if g == nil || len(g.Stops) < 2 {
			return &OperationError{Op: "SetFill", Message: "gradient requires at least 2 stops", Err: ErrInvalidArgument}
		}
		if len(g.Stops) > MaxGradientStops {
			return &OperationError{Op: "SetFill", Message: "gradient exceeds MaxGradientStops", Err: ErrLimitExceeded}
		}
		prev := int32(-1)
		for _, st := range g.Stops {
			if st.Position < 0 || st.Position > 100000 || st.Position <= prev {
				return &OperationError{Op: "SetFill", Message: "gradient stop positions must increase in 0..100000", Err: ErrInvalidArgument}
			}
			prev = st.Position
			if !st.Color.Valid() {
				return &OperationError{Op: "SetFill", Message: "gradient stop requires Color", Err: ErrInvalidArgument}
			}
			if st.Alpha.Set && (st.Alpha.Value < 0 || st.Alpha.Value > 1) {
				return &OperationError{Op: "SetFill", Message: "gradient alpha must be in [0,1]", Err: ErrInvalidArgument}
			}
		}
	}
	return nil
}

func validateLineSpec(spec LineSpec) error {
	if spec.Width < 0 {
		return &OperationError{Op: "SetLine", Message: "line width must be >= 0", Err: ErrInvalidArgument}
	}
	if spec.Dash != "" && !presetDashAllowed[spec.Dash] {
		return &OperationError{Op: "SetLine", Message: "unsupported dash preset " + spec.Dash, Err: ErrInvalidArgument}
	}
	for _, d := range spec.CustomDash {
		if d.D < 0 || d.Sp < 0 {
			return &OperationError{Op: "SetLine", Message: "custom dash stops must be >= 0", Err: ErrInvalidArgument}
		}
	}
	if spec.Cap != "" {
		switch spec.Cap {
		case "flat", "rnd", "sq":
		default:
			return &OperationError{Op: "SetLine", Message: "unsupported line cap " + spec.Cap, Err: ErrInvalidArgument}
		}
	}
	if spec.Join != "" {
		switch spec.Join {
		case "round", "bevel", "miter":
		default:
			return &OperationError{Op: "SetLine", Message: "unsupported line join " + spec.Join, Err: ErrInvalidArgument}
		}
	}
	if spec.Join == "miter" && spec.MiterLimit < 0 {
		return &OperationError{Op: "SetLine", Message: "miter limit must be >= 0", Err: ErrInvalidArgument}
	}
	for _, e := range []*LineEnd{spec.HeadEnd, spec.TailEnd} {
		if e == nil {
			continue
		}
		if e.Type != "" {
			switch e.Type {
			case "none", "triangle", "stealth", "diamond", "oval", "arrow":
			default:
				return &OperationError{Op: "SetLine", Message: "unsupported line end type " + e.Type, Err: ErrInvalidArgument}
			}
		}
		if e.Width != "" && !sizeTok(e.Width) {
			return &OperationError{Op: "SetLine", Message: "unsupported line end width " + e.Width, Err: ErrInvalidArgument}
		}
		if e.Length != "" && !sizeTok(e.Length) {
			return &OperationError{Op: "SetLine", Message: "unsupported line end length " + e.Length, Err: ErrInvalidArgument}
		}
	}
	if spec.Fill != nil {
		return validateFillSpec(*spec.Fill)
	}
	return nil
}

func sizeTok(v string) bool { return v == "sm" || v == "med" || v == "lg" }

func colorFragment(prefix string, c ColorSpec, alpha Optional[float64]) (string, error) {
	if !c.Valid() {
		return "", &OperationError{Op: "fill", Message: "color is not set", Err: ErrInvalidArgument}
	}
	attr := "val"
	alphaFrag := alphaFragment(prefix, alpha)
	closeTag := func(name string) string {
		if alphaFrag == "" {
			return "/>"
		}
		return ">" + alphaFrag + "</" + prefix + ":" + name + ">"
	}
	if c.Scheme != "" {
		return "<" + prefix + ":schemeClr " + attr + `="` + c.Scheme + `"` + closeTag("schemeClr"), nil
	}
	rgb := strings.TrimPrefix(strings.ToUpper(c.RGB), "#")
	if len(rgb) != 6 {
		return "", &OperationError{Op: "fill", Message: "sRGB must be RRGGBB", Err: ErrInvalidArgument}
	}
	return "<" + prefix + ":srgbClr " + attr + `="` + rgb + `"` + closeTag("srgbClr"), nil
}

func alphaFragment(prefix string, alpha Optional[float64]) string {
	if !alpha.Set {
		return ""
	}
	val := int64(math.Round(alpha.Value * 100000))
	return "<" + prefix + `:alpha val="` + strconv.FormatInt(val, 10) + `"/>`
}

// buildFillFragment 构造 a:noFill / a:solidFill / a:gradFill 片段。
func buildFillFragment(prefix string, spec FillSpec) (string, error) {
	if err := validateFillSpec(spec); err != nil {
		return "", err
	}
	switch spec.Kind {
	case FillNone:
		return "<" + prefix + ":noFill/>", nil
	case FillSolid:
		clr, err := colorFragment(prefix, spec.Color, spec.Alpha)
		if err != nil {
			return "", err
		}
		return "<" + prefix + ":solidFill>" + clr + "</" + prefix + ":solidFill>", nil
	case FillGradient:
		g := spec.Gradient
		var b strings.Builder
		b.WriteString("<" + prefix + ":gradFill><" + prefix + ":gsLst>")
		for _, st := range g.Stops {
			clr, err := colorFragment(prefix, st.Color, st.Alpha)
			if err != nil {
				return "", err
			}
			b.WriteString("<" + prefix + `:gs pos="` + strconv.FormatInt(int64(st.Position), 10) + `">`)
			b.WriteString(clr)
			b.WriteString("</" + prefix + ":gs>")
		}
		b.WriteString("</" + prefix + ":gsLst>")
		kind := g.Kind
		if kind == "" {
			kind = "linear"
		}
		if kind == "linear" {
			scaled := ""
			if g.Scaled.Set {
				if g.Scaled.Value {
					scaled = ` scaled="1"`
				} else {
					scaled = ` scaled="0"`
				}
			}
			b.WriteString("<" + prefix + `:lin ang="` + strconv.FormatInt(g.Angle, 10) + `"` + scaled + "/>")
		} else if kind == "path" {
			pt := g.PathType
			if pt == "" {
				pt = "shape"
			}
			switch pt {
			case "shape", "rect", "circle":
			default:
				return "", &OperationError{Op: "SetFill", Message: "unsupported path gradient type " + pt, Err: ErrInvalidArgument}
			}
			b.WriteString("<" + prefix + `:path path="` + pt + `">`)
			for _, v := range []int32{g.PathLeft, g.PathTop, g.PathRight, g.PathBottom} {
				if v < 0 || v > 100000 {
					return "", &OperationError{Op: "SetFill", Message: "path rect must be in 0..100000", Err: ErrInvalidArgument}
				}
			}
			if g.PathLeft != 0 || g.PathTop != 0 || g.PathRight != 0 || g.PathBottom != 0 {
				b.WriteString("<" + prefix + `:fillToRect l="` + strconv.FormatInt(int64(g.PathLeft), 10) +
					`" t="` + strconv.FormatInt(int64(g.PathTop), 10) +
					`" r="` + strconv.FormatInt(int64(g.PathRight), 10) +
					`" b="` + strconv.FormatInt(int64(g.PathBottom), 10) + `"/>`)
			}
			b.WriteString("</" + prefix + ":path>")
		} else {
			return "", &OperationError{Op: "SetFill", Message: "unsupported gradient kind " + kind, Err: ErrInvalidArgument}
		}
		b.WriteString("</" + prefix + ":gradFill>")
		return b.String(), nil
	}
	return "", &OperationError{Op: "SetFill", Message: "unsupported fill kind", Err: ErrUnsupportedEdit}
}

func buildLineFragment(prefix string, spec LineSpec) (string, error) {
	if err := validateLineSpec(spec); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("<" + prefix + ":ln")
	if spec.Width > 0 {
		b.WriteString(` w="` + strconv.FormatInt(int64(spec.Width), 10) + `"`)
	}
	if spec.Cap != "" {
		b.WriteString(` cap="` + spec.Cap + `"`)
	}
	b.WriteString(">")
	if spec.NoLine {
		b.WriteString("<" + prefix + ":noFill/>")
	} else if spec.Fill != nil {
		frag, err := buildFillFragment(prefix, *spec.Fill)
		if err != nil {
			return "", err
		}
		b.WriteString(frag)
	}
	if len(spec.CustomDash) > 0 {
		b.WriteString("<" + prefix + ":custDash>")
		for _, d := range spec.CustomDash {
			b.WriteString("<" + prefix + `:dsp d="` + strconv.FormatInt(int64(d.D), 10) + `" sp="` + strconv.FormatInt(int64(d.Sp), 10) + `"/>`)
		}
		b.WriteString("</" + prefix + ":custDash>")
	} else if spec.Dash != "" {
		b.WriteString("<" + prefix + `:prstDash val="` + spec.Dash + `"/>`)
	}
	switch spec.Join {
	case "round":
		b.WriteString("<" + prefix + ":round/>")
	case "bevel":
		b.WriteString("<" + prefix + ":bevel/>")
	case "miter":
		if spec.MiterLimit > 0 {
			b.WriteString("<" + prefix + `:miter lim="` + strconv.FormatInt(int64(spec.MiterLimit), 10) + `"/>`)
		} else {
			b.WriteString("<" + prefix + ":miter/>")
		}
	}
	writeLineEnd := func(name string, e *LineEnd) {
		if e == nil {
			return
		}
		b.WriteString("<" + prefix + ":" + name)
		if e.Type != "" {
			b.WriteString(` type="` + e.Type + `"`)
		}
		if e.Width != "" {
			b.WriteString(` w="` + e.Width + `"`)
		}
		if e.Length != "" {
			b.WriteString(` len="` + e.Length + `"`)
		}
		b.WriteString("/>")
	}
	writeLineEnd("headEnd", spec.HeadEnd)
	writeLineEnd("tailEnd", spec.TailEnd)
	b.WriteString("</" + prefix + ":ln>")
	return b.String(), nil
}

// SetFill 写入形状填充（spPr 内的填充子元素）。
func (s *shapeNode) SetFill(spec FillSpec) error {
	frag, err := buildFillFragment("a", spec)
	if err != nil {
		return Annotate(err, "Shape.SetFill")
	}
	return s.setSpPrChild("Shape.SetFill", frag, "fill")
}

// SetLine 写入形状线条（spPr/a:ln）。
func (s *shapeNode) SetLine(spec LineSpec) error {
	frag, err := buildLineFragment("a", spec)
	if err != nil {
		return Annotate(err, "Shape.SetLine")
	}
	return s.setSpPrChild("Shape.SetLine", frag, "line")
}

var fillChildNames = map[string]bool{"noFill": true, "solidFill": true, "gradFill": true, "pattFill": true, "blipFill": true, "grpFill": true}

// setSpPrChild 在 spPr 内替换/插入 fill 或 line 子元素。
func (s *shapeNode) setSpPrChild(op, frag, family string) error {
	doc, patch, err := s.spPrChildPatch(op, frag, family)
	if err != nil {
		return err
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

// spPrChildPatch 返回 spPr 内 fill/line 的唯一补丁，供单形状与批量入口复用。
func (s *shapeNode) spPrChildPatch(op, frag, family string) (*xmlstore.XMLDocument, xmlstore.SpanPatch, error) {
	doc, el, err := s.locate()
	if err != nil {
		return nil, xmlstore.SpanPatch{}, Annotate(err, op)
	}
	sp := childOfKind(doc, el, nsPresentationML, "spPr", 0)
	if sp == nil {
		return nil, xmlstore.SpanPatch{}, &OperationError{Op: op, Part: string(s.part), Message: "shape has no p:spPr", Err: ErrUnsupportedEdit}
	}
	if sp.SelfClosing() {
		return nil, xmlstore.SpanPatch{}, &OperationError{Op: op, Part: string(s.part), Message: "p:spPr is self-closing", Err: ErrUnsupportedEdit}
	}
	var existing *xmlstore.NodeRecord
	for _, cid := range sp.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML {
			continue
		}
		if family == "fill" && fillChildNames[c.Local()] {
			existing = c
			break
		}
		if family == "line" && c.Local() == "ln" {
			existing = c
			break
		}
	}
	if existing != nil {
		return doc, xmlstore.SpanPatch{Start: existing.Source.Start, End: existing.Source.End, Replacement: []byte(frag)}, nil
	}
	var anchor *xmlstore.NodeRecord
	for _, cid := range sp.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML {
			continue
		}
		local := c.Local()
		if family == "fill" {
			if local == "ln" || local == "effectLst" || local == "effectDag" || local == "scene3d" || local == "sp3d" || local == "extLst" {
				anchor = c
				break
			}
		} else if local == "effectLst" || local == "effectDag" || local == "scene3d" || local == "sp3d" || local == "extLst" {
			anchor = c
			break
		}
	}
	var patch xmlstore.SpanPatch
	if anchor != nil {
		patch, err = xmlstore.InsertBefore(anchor, []byte(frag))
	} else {
		patch, err = xmlstore.AppendChild(sp, []byte(frag))
	}
	if err != nil {
		return nil, xmlstore.SpanPatch{}, Annotate(mapXMLError(err), op)
	}
	return doc, patch, nil
}
