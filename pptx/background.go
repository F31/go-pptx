package pptx

import (
	"context"

	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// MaxBackgroundMediaBytes 是单张图片背景的输入上限。
const MaxBackgroundMediaBytes = int64(64 << 20)

// BackgroundInfo 是本地背景的存在性与类别；Local=false 表示沿用
// 版式/母版背景。
//
// Stable: 字段集在 v2.3 后保持稳定；仅允许追加新字段。
type BackgroundInfo struct {
	Local        bool
	FollowMaster bool
	Kind         string // solid / gradient / image / theme / unknown
}

// BackgroundImage 是图片背景输入（首版只支持 stretch）。
type BackgroundImage struct {
	Source  MediaSource
	AltText string
}

// BackgroundSpec 是 slide/layout/master 背景写侧。FollowMaster=true 时
// 删除本地背景并恢复继承；否则 Fill 与 Image 必须恰好设置一个。
//
// Stable: 字段集在 v2.3 后保持稳定；仅允许追加新字段。
type BackgroundSpec struct {
	FollowMaster bool
	Fill         *FillSpec
	Image        *BackgroundImage
}

// SetBackground 设置页面背景并返回错误。
func (s *Slide) SetBackground(ctx context.Context, spec BackgroundSpec) error {
	if err := s.alive(); err != nil {
		return Annotate(err, "Slide.SetBackground")
	}
	return s.p.setBackgroundForPart(ctx, s.part, spec, "Slide.SetBackground")
}

// Background 返回页面本地背景状态。
func (s *Slide) Background() (BackgroundInfo, error) {
	if err := s.alive(); err != nil {
		return BackgroundInfo{}, Annotate(err, "Slide.Background")
	}
	return s.p.backgroundOf(s.part, "Slide.Background")
}

// SetBackground 设置版式背景。
func (l *LayoutRef) SetBackground(ctx context.Context, spec BackgroundSpec) error {
	if l == nil || l.p == nil || l.p.closed {
		return Annotate(ErrClosed, "LayoutRef.SetBackground")
	}
	return l.p.setBackgroundForPart(ctx, l.part, spec, "LayoutRef.SetBackground")
}

// Background 返回版式本地背景状态。
func (l *LayoutRef) Background() (BackgroundInfo, error) {
	if l == nil || l.p == nil || l.p.closed {
		return BackgroundInfo{}, Annotate(ErrClosed, "LayoutRef.Background")
	}
	return l.p.backgroundOf(l.part, "LayoutRef.Background")
}

func (p *Presentation) setBackgroundForPart(ctx context.Context, part opc.PartName, spec BackgroundSpec, op string) error {
	if spec.FollowMaster {
		if spec.Fill != nil || spec.Image != nil {
			return &OperationError{Op: op, Message: "FollowMaster is mutually exclusive with Fill/Image", Err: ErrInvalidArgument}
		}
	} else if (spec.Fill == nil) == (spec.Image == nil) {
		return &OperationError{Op: op, Message: "exactly one of Fill/Image is required", Err: ErrInvalidArgument}
	}
	doc, cSld, err := p.cSldOf(part, op)
	if err != nil {
		return err
	}
	old := childOfKind(doc, cSld, nsPresentationML, "bg", 0)
	if spec.FollowMaster {
		if old == nil {
			return nil
		}
		out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{{Start: old.Source.Start, End: old.Source.End}})
		if err != nil {
			return Annotate(mapXMLError(err), op)
		}
		return applySinglePartPatch(p, part, out)
	}
	var frag string
	var mediaOp *editplan.Operation
	var relOp *editplan.Operation
	if spec.Fill != nil {
		f, err := buildFillFragment("a", *spec.Fill)
		if err != nil {
			return Annotate(err, op)
		}
		frag = `<p:bg><p:bgPr>` + f + `<a:effectLst/></p:bgPr></p:bg>`
	} else {
		if spec.Image.Source == nil {
			return &OperationError{Op: op, Message: "image background source is nil", Err: ErrInvalidArgument}
		}
		data, err := readMedia(ctx, spec.Image.Source)
		if err != nil {
			return Annotate(err, op)
		}
		if int64(len(data)) > MaxBackgroundMediaBytes {
			return &OperationError{Op: op, Message: "background image exceeds MaxBackgroundMediaBytes", Err: ErrLimitExceeded}
		}
		kind, err := probeImage(data, spec.Image.Source.DeclaredType())
		if err != nil {
			return Annotate(err, op)
		}
		mediaName, mo, err := p.planMedia(data, kind)
		if err != nil {
			return Annotate(err, op)
		}
		rid, ro, err := relForMediaPlan(p, part, mediaName)
		if err != nil {
			return Annotate(err, op)
		}
		mediaOp, relOp = mo, ro
		frag = `<p:bg><p:bgPr><a:blipFill><a:blip r:embed="` + rid + `"/><a:stretch><a:fillRect/></a:stretch></a:blipFill><a:effectLst/></p:bgPr></p:bg>`
	}
	var patch xmlstore.SpanPatch
	if old != nil {
		patch = xmlstore.SpanPatch{Start: old.Source.Start, End: old.Source.End, Replacement: []byte(frag)}
	} else {
		tree := childOfKind(doc, cSld, nsPresentationML, "spTree", 0)
		if tree == nil {
			return &OperationError{Op: op, Part: string(part), Message: "cSld has no spTree", Err: ErrMalformedPackage}
		}
		patch, err = xmlstore.InsertBefore(tree, []byte(frag))
		if err != nil {
			return Annotate(mapXMLError(err), op)
		}
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	ops := make([]editplan.Operation, 0, 3)
	if mediaOp != nil {
		ops = append(ops, *mediaOp)
	}
	if relOp != nil {
		ops = append(ops, *relOp)
	}
	ops = append(ops, editplan.Patch(part, out))
	return applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...))
}

func (p *Presentation) cSldOf(part opc.PartName, op string) (*xmlstore.XMLDocument, *xmlstore.NodeRecord, error) {
	doc, err := p.docOf(part)
	if err != nil {
		return nil, nil, Annotate(err, op)
	}
	cSld := childOfKind(doc, doc.Root(), nsPresentationML, "cSld", 0)
	if cSld == nil {
		return nil, nil, &OperationError{Op: op, Part: string(part), Message: "part has no p:cSld", Err: ErrMalformedPackage}
	}
	return doc, cSld, nil
}

func (p *Presentation) backgroundOf(part opc.PartName, op string) (BackgroundInfo, error) {
	doc, cSld, err := p.cSldOf(part, op)
	if err != nil {
		return BackgroundInfo{}, err
	}
	bg := childOfKind(doc, cSld, nsPresentationML, "bg", 0)
	if bg == nil {
		return BackgroundInfo{FollowMaster: true}, nil
	}
	out := BackgroundInfo{Local: true}
	pr := childOfKind(doc, bg, nsPresentationML, "bgPr", 0)
	if pr == nil {
		out.Kind = "theme"
		return out, nil
	}
	for _, cid := range pr.Children {
		c := doc.Node(cid)
		if c.Namespace != nsDrawingML {
			continue
		}
		switch c.Local() {
		case "noFill":
			out.Kind = "none"
		case "solidFill":
			out.Kind = "solid"
		case "gradFill":
			out.Kind = "gradient"
		case "blipFill":
			out.Kind = "image"
		default:
			out.Kind = "unknown"
		}
		return out, nil
	}
	out.Kind = "unknown"
	return out, nil
}
