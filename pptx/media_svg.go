package pptx

import (
	"context"
	"strings"

	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// MaxSVGBytes 是单个 SVG 输入上限（只存储，不解析几何）。
const MaxSVGBytes = 8 << 20

// svgBlipExtURI 是 PowerPoint 认可的 SVG 扩展 URI。
const svgBlipExtURI = "{96DAC541-7B7A-43D3-8B79-37D633B846F1}"

// SVGPictureSpec 描述 SVG + 必选 PNG fallback 的图片创建。
type SVGPictureSpec struct {
	SVG          []byte
	Fallback     []byte
	X, Y         int64
	Width        int64
	Height       int64
	Fit          PictureFitMode
	Crop         *Crop
	AltText      string
	IsDecorative bool
}

// AddPictureWithSVG 写入 SVG 主资产与 fallback：主 a:blip 指向 fallback，
// SVG 通过 asvg:svgBlip 扩展关系引用。SVG 只存储、不解析、不执行。
func (s *Slide) AddPictureWithSVG(ctx context.Context, spec SVGPictureSpec) (*PictureShape, error) {
	const op = "Slide.AddPictureWithSVG"
	if err := s.alive(); err != nil {
		return nil, Annotate(err, op)
	}
	if len(spec.SVG) == 0 || len(spec.Fallback) == 0 {
		return nil, &OperationError{Op: op, Message: "SVG and fallback bytes are required", Err: ErrInvalidArgument}
	}
	if len(spec.SVG) > MaxSVGBytes {
		return nil, &OperationError{Op: op, Message: "SVG exceeds MaxSVGBytes", Err: ErrLimitExceeded}
	}
	if err := validateSVG(spec.SVG); err != nil {
		return nil, Annotate(err, op)
	}
	fallbackKind, err := probeImage(spec.Fallback, "")
	if err != nil {
		return nil, Annotate(err, op)
	}
	ox, oy, cx, cy, srcRect, err := pictureGeometry(fallbackKind, PictureSpec{
		X: spec.X, Y: spec.Y, Width: spec.Width, Height: spec.Height,
		Fit: spec.Fit, Crop: spec.Crop, AltText: spec.AltText, IsDecorative: spec.IsDecorative,
	})
	if err != nil {
		return nil, Annotate(err, op)
	}

	p := s.p
	doc, tree, err := s.slideTree()
	if err != nil {
		return nil, Annotate(err, op)
	}
	id, err := p.allocShapeID()
	if err != nil {
		return nil, Annotate(err, op)
	}
	fallbackName, fop, err := p.planMedia(spec.Fallback, fallbackKind)
	if err != nil {
		return nil, Annotate(err, op)
	}
	svgKind := imageKind{CT: "image/svg+xml", Ext: "svg", Width: fallbackKind.Width, Hgt: fallbackKind.Hgt, ByteSize: int64(len(spec.SVG))}
	svgName, sop, err := p.planMedia(spec.SVG, svgKind)
	if err != nil {
		return nil, Annotate(err, op)
	}
	rIDs, relOp, err := relsForMedia(p, s.part, fallbackName, svgName)
	if err != nil {
		return nil, Annotate(err, op)
	}
	frag, err := buildSVGPicFragment(id, ox, oy, cx, cy, rIDs[0], rIDs[1], srcRect, spec.AltText, spec.IsDecorative)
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
	ops := make([]editplan.Operation, 0, 4)
	if fop != nil {
		ops = append(ops, *fop)
	}
	if sop != nil {
		ops = append(ops, *sop)
	}
	if relOp != nil {
		ops = append(ops, *relOp)
	}
	ops = append(ops, editplan.Patch(s.part, out))
	if err := applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return nil, Annotate(err, op)
	}
	return s.lastPicHandle(), nil
}

func validateSVG(svg []byte) error {
	if len(svg) > MaxSVGBytes {
		return &OperationError{Op: "SVG", Message: "SVG exceeds MaxSVGBytes", Err: ErrLimitExceeded}
	}
	s := strings.ToLower(string(svg))
	for _, bad := range []string{"<script", "<foreignobject", "javascript:", "onload=", "onerror=", "onclick="} {
		if strings.Contains(s, bad) {
			return &OperationError{Op: "SVG", Message: "unsafe SVG construct: " + bad, Err: ErrValidationFailed}
		}
	}
	for _, attr := range []string{`href="http`, `href='http`, `href="file`, `href='file`, `href="ftp`, `href='ftp`, `xlink:href="http`, `xlink:href='http`, `xlink:href="file`, `xlink:href='file`} {
		if strings.Contains(s, attr) {
			return &OperationError{Op: "SVG", Message: "SVG external reference is not allowed", Err: ErrValidationFailed}
		}
	}
	return nil
}

func buildSVGPicFragment(id, ox, oy, cx, cy int64, fallbackRID, svgRID, srcRect, altText string, decorative bool) (string, error) {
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
			return "", err
		}
		sb.WriteString(` descr="` + esc + `"`)
	}
	sb.WriteString(`/><p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr><p:nvPr/></p:nvPicPr>`)
	sb.WriteString(`<p:blipFill>`)
	sb.WriteString(srcRect)
	sb.WriteString(`<a:blip r:embed="` + fallbackRID + `"><a:extLst><a:ext uri="` + svgBlipExtURI + `" xmlns:asvg="http://schemas.microsoft.com/office/drawing/2016/SVG/main"><asvg:svgBlip r:embed="` + svgRID + `"/></a:ext></a:extLst></a:blip>`)
	sb.WriteString(`<a:stretch><a:fillRect/></a:stretch></p:blipFill>`)
	sb.WriteString(`<p:spPr><a:xfrm><a:off x="` + intString64(ox) + `" y="` + intString64(oy) + `"/><a:ext cx="` + intString64(cx) + `" cy="` + intString64(cy) + `"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr></p:pic>`)
	return sb.String(), nil
}

// relsForMedia 在同一关系流补丁中为多个媒体分配 rId，避免两次调用
// 读到同一基线导致 rId 冲突。
func relsForMedia(p *Presentation, part opc.PartName, media ...opc.PartName) ([]string, *editplan.Operation, error) {
	base, err := relsXML(p, part)
	if err != nil {
		return nil, nil, err
	}
	if base == nil {
		return nil, nil, &OperationError{Op: "media rels", Part: string(part), Message: "part has no relationships", Err: ErrMalformedPackage}
	}
	existing, ok, err := p.relsOf(part)
	if err != nil {
		return nil, nil, err
	}
	out := base
	rids := make([]string, 0, len(media))
	for _, target := range media {
		rid := ""
		if ok {
			for _, rel := range existing {
				if rel.Mode == opc.TargetInternal && rel.Type == relImage && rel.TargetPart == target {
					rid = rel.ID
					break
				}
			}
		}
		if rid == "" {
			rid = nextRID(out)
			out = insertRel(out, `<Relationship Id="`+rid+`" Type="`+relImage+`" Target="../media/`+slideName(target)+`"/>`)
		}
		rids = append(rids, rid)
	}
	if string(out) == string(base) {
		return rids, nil, nil
	}
	op := relsPlanOp(p, part, out)
	return rids, &op, nil
}
