package pptx

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// MaxCustomPaths 是单个自定义形状允许的最大路径数。
const MaxCustomPaths = 256

// MaxCustomPathCommands 是单个自定义形状允许的最大路径命令总数。
const MaxCustomPathCommands = 4096

// MaxCustomGuides 是单个自定义形状允许的最大 guide 数。
const MaxCustomGuides = 1024

// CustomShapeSpec 是自定义几何形状的写侧规格。Paths 复用读侧 GeomPath。
type CustomShapeSpec struct {
	X, Y          int64
	Width, Height int64
	Paths         []GeomPath
	Guides        []GeomGuide
	Name          string
	Text          string
	AltText       string
	IsDecorative  bool
}

// AddCustomShape 在页面追加自定义几何形状（z-order 最上层）。
func (s *Slide) AddCustomShape(spec CustomShapeSpec) (*AutoShape, error) {
	const op = "Slide.AddCustomShape"
	if err := s.alive(); err != nil {
		return nil, Annotate(err, op)
	}
	if spec.Width <= 0 || spec.Height <= 0 {
		return nil, &OperationError{Op: op, Message: "width/height must be > 0", Err: ErrInvalidArgument}
	}
	geom, err := buildCustGeom(spec)
	if err != nil {
		return nil, Annotate(err, op)
	}
	frag, err := buildSpFragmentWithGeom(spKindAutoShape, spec.X, spec.Y, spec.Width, spec.Height, geom, spec.Name, spec.Text, BodyProps{}, spec.AltText, spec.IsDecorative)
	if err != nil {
		return nil, Annotate(err, op)
	}
	return s.appendSpFragment(op, frag)
}

func buildCustGeom(spec CustomShapeSpec) (string, error) {
	if len(spec.Paths) == 0 {
		return "", &OperationError{Op: "AddCustomShape", Message: "at least one path is required", Err: ErrInvalidArgument}
	}
	if len(spec.Paths) > MaxCustomPaths {
		return "", &OperationError{Op: "AddCustomShape", Message: "too many paths", Err: ErrLimitExceeded}
	}
	guides, err := buildGuideList(spec.Guides)
	if err != nil {
		return "", err
	}
	total := 0
	var sb strings.Builder
	sb.WriteString(`<a:custGeom><a:avLst/>` + guides + `<a:ahLst/><a:cxnLst/><a:rect l="l" t="t" r="r" b="b"/><a:pathLst>`)
	for _, p := range spec.Paths {
		w, h := p.Width, p.Height
		if w == 0 {
			w = EMU(spec.Width)
		}
		if h == 0 {
			h = EMU(spec.Height)
		}
		if w <= 0 || h <= 0 {
			return "", &OperationError{Op: "AddCustomShape", Message: "path width/height must be > 0", Err: ErrInvalidArgument}
		}
		if p.Fill != "" && !validGeomToken(p.Fill) {
			return "", &OperationError{Op: "AddCustomShape", Message: "invalid path fill " + p.Fill, Err: ErrInvalidArgument}
		}
		if p.Stroke != "" && !validGeomToken(p.Stroke) {
			return "", &OperationError{Op: "AddCustomShape", Message: "invalid path stroke " + p.Stroke, Err: ErrInvalidArgument}
		}
		sb.WriteString(`<a:path w="` + strconv.FormatInt(int64(w), 10) + `" h="` + strconv.FormatInt(int64(h), 10) + `"`)
		if p.Fill != "" {
			sb.WriteString(` fill="` + p.Fill + `"`)
		}
		if p.Stroke != "" {
			sb.WriteString(` stroke="` + p.Stroke + `"`)
		}
		sb.WriteString(`>`)
		for _, c := range p.Commands {
			total++
			if total > MaxCustomPathCommands {
				return "", &OperationError{Op: "AddCustomShape", Message: "too many path commands", Err: ErrLimitExceeded}
			}
			if err := writePathCommand(&sb, c); err != nil {
				return "", err
			}
		}
		sb.WriteString(`</a:path>`)
	}
	sb.WriteString(`</a:pathLst></a:custGeom>`)
	return sb.String(), nil
}

func writePathCommand(sb *strings.Builder, c PathCommand) error {
	switch c.Kind {
	case "moveTo", "lnTo":
		if len(c.Points) != 1 {
			return &OperationError{Op: "AddCustomShape", Message: c.Kind + " requires 1 point", Err: ErrInvalidArgument}
		}
	case "cubicBezTo":
		if len(c.Points) != 3 {
			return &OperationError{Op: "AddCustomShape", Message: "cubicBezTo requires 3 points", Err: ErrInvalidArgument}
		}
	case "quadBezTo":
		if len(c.Points) != 2 {
			return &OperationError{Op: "AddCustomShape", Message: "quadBezTo requires 2 points", Err: ErrInvalidArgument}
		}
	case "close":
		if len(c.Points) != 0 {
			return &OperationError{Op: "AddCustomShape", Message: "close takes no points", Err: ErrInvalidArgument}
		}
		sb.WriteString(`<a:close/>`)
		return nil
	case "arcTo":
		if len(c.Points) != 1 {
			return &OperationError{Op: "AddCustomShape", Message: "arcTo requires 1 point", Err: ErrInvalidArgument}
		}
		if c.WR <= 0 || c.HR <= 0 {
			return &OperationError{Op: "AddCustomShape", Message: "arcTo requires positive wR/hR", Err: ErrInvalidArgument}
		}
		sb.WriteString(`<a:arcTo wR="` + strconv.FormatInt(int64(c.WR), 10) + `" hR="` + strconv.FormatInt(int64(c.HR), 10) + `" stAng="` + strconv.FormatInt(c.StartAngle, 10) + `" swAng="` + strconv.FormatInt(c.SwingAngle, 10) + `">`)
		writePoint(sb, c.Points[0])
		sb.WriteString(`</a:arcTo>`)
		return nil
	default:
		return &OperationError{Op: "AddCustomShape", Message: "unsupported path command " + c.Kind, Err: ErrUnsupportedEdit}
	}
	sb.WriteString(`<a:` + c.Kind + `>`)
	for _, pt := range c.Points {
		writePoint(sb, pt)
	}
	sb.WriteString(`</a:` + c.Kind + `>`)
	return nil
}

func writePoint(sb *strings.Builder, pt Point) {
	sb.WriteString(`<a:pt x="` + strconv.FormatInt(int64(pt.X), 10) + `" y="` + strconv.FormatInt(int64(pt.Y), 10) + `"/>`)
}

func buildGuideList(guides []GeomGuide) (string, error) {
	if len(guides) == 0 {
		return `<a:gdLst/>`, nil
	}
	if len(guides) > MaxCustomGuides {
		return "", &OperationError{Op: "AddCustomShape", Message: "too many guides", Err: ErrLimitExceeded}
	}
	seen := make(map[string]bool, len(guides))
	var sb strings.Builder
	sb.WriteString(`<a:gdLst>`)
	for _, g := range guides {
		if g.Name == "" || g.Fmla == "" {
			return "", &OperationError{Op: "AddCustomShape", Message: "guide name/formula required", Err: ErrInvalidArgument}
		}
		if seen[g.Name] {
			return "", &OperationError{Op: "AddCustomShape", Message: "duplicate guide " + g.Name, Err: ErrInvalidArgument}
		}
		seen[g.Name] = true
		name, err := xmlstore.EscapeAttrValue(g.Name, '"')
		if err != nil {
			return "", mapXMLError(err)
		}
		fmla, err := xmlstore.EscapeAttrValue(g.Fmla, '"')
		if err != nil {
			return "", mapXMLError(err)
		}
		sb.WriteString(`<a:gd name="` + name + `" fmla="` + fmla + `"/>`)
	}
	sb.WriteString(`</a:gdLst>`)
	return sb.String(), nil
}

func validGeomToken(s string) bool {
	if s == "" {
		return false
	}
	return !strings.ContainsAny(s, " \t\r\n<>&\"'")
}
