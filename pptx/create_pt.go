package pptx

import "context"

// Stable: TextBoxSpecPt 是以 pt 为单位的新建文本框规格。
//
// 几何由 Rect 的 EMU() 统一取整；其余字段与 TextBoxSpec 语义一致。
// 这是新增输入路径，不改变 TextBoxSpec / AddTextBox 的既有行为。
type TextBoxSpecPt struct {
	Rect         PtRect
	Name         string
	Text         string
	Body         BodyProps
	AltText      string
	IsDecorative bool
}

// Stable: AutoShapeSpecPt 是以 pt 为单位的新建自选图形规格。
//
// 几何由 Rect 的 EMU() 统一取整；Geometry 与 AutoShapeSpec 语义一致。
type AutoShapeSpecPt struct {
	Rect         PtRect
	Geometry     string
	Name         string
	Text         string
	AltText      string
	IsDecorative bool
}

// Stable: PictureSpecPt 是以 pt 为单位的新建图片规格。
//
// FitOriginalSize 只使用 Rect.X0/Y0；Rect.X1/Y1 被忽略。其它 Fit 模式
// 要求 Rect 是正向矩形且宽高 > 0。
type PictureSpecPt struct {
	Rect         PtRect
	Fit          PictureFitMode
	Crop         *Crop
	AltText      string
	IsDecorative bool
}

// AddTextBoxPt 是 AddTextBox 的 pt 输入重载。
func (s *Slide) AddTextBoxPt(spec TextBoxSpecPt) (*TextShape, error) {
	r, err := spec.Rect.EMU()
	if err != nil {
		return nil, Annotate(err, "Slide.AddTextBoxPt")
	}
	return s.AddTextBox(TextBoxSpec{
		X: int64(r.X), Y: int64(r.Y), Width: int64(r.W), Height: int64(r.H),
		Name: spec.Name, Text: spec.Text, Body: spec.Body, AltText: spec.AltText, IsDecorative: spec.IsDecorative,
	})
}

// AddAutoShapePt 是 AddAutoShape 的 pt 输入重载。
func (s *Slide) AddAutoShapePt(spec AutoShapeSpecPt) (*AutoShape, error) {
	r, err := spec.Rect.EMU()
	if err != nil {
		return nil, Annotate(err, "Slide.AddAutoShapePt")
	}
	return s.AddAutoShape(AutoShapeSpec{
		X: int64(r.X), Y: int64(r.Y), Width: int64(r.W), Height: int64(r.H),
		Geometry: spec.Geometry, Name: spec.Name, Text: spec.Text,
		AltText: spec.AltText, IsDecorative: spec.IsDecorative,
	})
}

// AddPicturePt 是 AddPicture 的 pt 输入重载。
func (s *Slide) AddPicturePt(ctx context.Context, src MediaSource, spec PictureSpecPt) (*PictureShape, error) {
	r, err := pictureRectEMU(spec.Rect, spec.Fit)
	if err != nil {
		return nil, Annotate(err, "Slide.AddPicturePt")
	}
	return s.AddPicture(ctx, src, PictureSpec{
		X: int64(r.X), Y: int64(r.Y), Width: int64(r.W), Height: int64(r.H),
		Fit: spec.Fit, Crop: spec.Crop, AltText: spec.AltText, IsDecorative: spec.IsDecorative,
	})
}

// pictureRectEMU 转换图片矩形；FitOriginalSize 只取左上角坐标。
func pictureRectEMU(r PtRect, fit PictureFitMode) (Rect, error) {
	if fit != FitOriginalSize {
		return r.EMU()
	}
	x, err := ptToEMU(r.X0, "X0")
	if err != nil {
		return Rect{}, err
	}
	y, err := ptToEMU(r.Y0, "Y0")
	if err != nil {
		return Rect{}, err
	}
	return Rect{X: x, Y: y}, nil
}
