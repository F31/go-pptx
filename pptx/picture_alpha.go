package pptx

import (
	"math"
	"strconv"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// SetTransparency 设置图片透明度（0=不透明，100=全透明）。
// 写 p:pic/p:blipFill/a:blip/a:alphaModFix@amt。
func (p *PictureShape) SetTransparency(percent float64) error {
	const op = "PictureShape.SetTransparency"
	if math.IsNaN(percent) || math.IsInf(percent, 0) || percent < 0 || percent > 100 {
		return &OperationError{Op: op, Message: "transparency must be finite in [0,100]", Err: ErrInvalidArgument}
	}
	doc, el, err := p.locate()
	if err != nil {
		return Annotate(err, op)
	}
	blipFill := childOfKind(doc, el, nsPresentationML, "blipFill", 0)
	if blipFill == nil {
		return &OperationError{Op: op, Part: string(p.part), Message: "picture has no p:blipFill", Err: ErrMalformedPackage}
	}
	blip := childOfKind(doc, blipFill, nsDrawingML, "blip", 0)
	if blip == nil {
		return &OperationError{Op: op, Part: string(p.part), Message: "picture has no a:blip", Err: ErrMalformedPackage}
	}
	amt := int64(math.Round((100 - percent) * 1000))
	frag := `<a:alphaModFix amt="` + strconv.FormatInt(amt, 10) + `"/>`
	patch, err := setLinkChild(doc, blip, "alphaModFix", frag)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{patch})
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(p.p, p.part, out); err != nil {
		return Annotate(err, op)
	}
	return nil
}

// Transparency 读回图片透明度（0=不透明，100=全透明）；无 alphaModFix 返回 0。
func (p *PictureShape) Transparency() (float64, error) {
	const op = "PictureShape.Transparency"
	doc, el, err := p.locate()
	if err != nil {
		return 0, Annotate(err, op)
	}
	blipFill := childOfKind(doc, el, nsPresentationML, "blipFill", 0)
	if blipFill == nil {
		return 0, nil
	}
	blip := childOfKind(doc, blipFill, nsDrawingML, "blip", 0)
	if blip == nil {
		return 0, nil
	}
	alpha := childOfKind(doc, blip, nsDrawingML, "alphaModFix", 0)
	if alpha == nil {
		return 0, nil
	}
	raw, ok := alpha.Attr("", "amt")
	if !ok {
		return 0, nil
	}
	amt, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, Annotate(err, op)
	}
	return float64(100000-amt) / 1000, nil
}
