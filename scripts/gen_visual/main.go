// Command gen_visual 生成 v2.3 视觉写入三客户端验证 fixtures。
//
// 用法（仓库根）：
//
//	go run ./scripts/gen_visual -out .l3-output/visual
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"

	"github.com/F31/go-pptx/v2/pptx"
)

func main() {
	out := ".l3-output/visual"
	if len(os.Args) == 3 && os.Args[1] == "-out" {
		out = os.Args[2]
	}
	if err := run(out); err != nil {
		fmt.Fprintln(os.Stderr, "gen_visual:", err)
		os.Exit(1)
	}
}

func run(out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	specs := []struct {
		file   string
		create func() (*pptx.Presentation, error)
	}{
		{"01-fill-line.pptx", fillLineDeck},
		{"02-background.pptx", backgroundDeck},
		{"03-image-crop-svg.pptx", imageDeck},
		{"04-theme-layout.pptx", themeLayoutDeck},
		{"05-batch-media.pptx", batchMediaDeck},
	}
	for _, spec := range specs {
		p, err := spec.create()
		if err != nil {
			return fmt.Errorf("%s: %w", spec.file, err)
		}
		path := filepath.Join(out, spec.file)
		_, err = p.Save(context.Background(), path, pptx.WithSaveOverwrite(true))
		closeErr := p.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", spec.file, err)
		}
		if closeErr != nil {
			return fmt.Errorf("%s close: %w", spec.file, closeErr)
		}
		fmt.Println("wrote", path)
	}
	return nil
}

func fillLineDeck() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout(p, "Blank"))
	if err != nil {
		return nil, err
	}
	rect, err := s.AddAutoShape(pptx.AutoShapeSpec{X: 838860, Y: 457200, Width: 3200000, Height: 1600000, Geometry: "rect"})
	if err != nil {
		return nil, err
	}
	if err := rect.SetFill(pptx.FillSpec{
		Kind:  pptx.FillGradient,
		Alpha: pptx.NewOptional(0.85),
		Gradient: &pptx.GradientSpec{
			Kind:  "linear",
			Angle: 5400000,
			Stops: []pptx.GradientStopSpec{
				{Position: 0, Color: pptx.ColorSpec{RGB: "4472C4"}},
				{Position: 100000, Color: pptx.ColorSpec{RGB: "ED7D31"}, Alpha: pptx.NewOptional(0.4)},
			},
		},
	}); err != nil {
		return nil, err
	}
	if err := rect.SetLine(pptx.LineSpec{
		Width:   25400,
		Fill:    &pptx.FillSpec{Kind: pptx.FillSolid, Color: pptx.ColorSpec{RGB: "000000"}},
		Dash:    "dash",
		Cap:     "rnd",
		Join:    "round",
		HeadEnd: &pptx.LineEnd{Type: "triangle", Width: "med", Length: "med"},
	}); err != nil {
		return nil, err
	}
	ellipse, err := s.AddAutoShape(pptx.AutoShapeSpec{X: 4600000, Y: 2000000, Width: 3000000, Height: 1800000, Geometry: "ellipse", Text: "Gradient + dash"})
	if err != nil {
		return nil, err
	}
	if err := ellipse.SetFill(pptx.FillSpec{
		Kind: pptx.FillGradient,
		Gradient: &pptx.GradientSpec{
			Kind: "path", PathType: "circle",
			Stops: []pptx.GradientStopSpec{
				{Position: 0, Color: pptx.ColorSpec{RGB: "FFFFFF"}},
				{Position: 100000, Color: pptx.ColorSpec{RGB: "0070C0"}},
			},
		},
	}); err != nil {
		return nil, err
	}
	if err := ellipse.SetLine(pptx.LineSpec{NoLine: true}); err != nil {
		return nil, err
	}
	return p, nil
}

func backgroundDeck() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	m, err := p.Master(0)
	if err != nil {
		return nil, err
	}
	if err := m.SetBackground(context.Background(), pptx.BackgroundSpec{Fill: &pptx.FillSpec{
		Kind: pptx.FillGradient,
		Gradient: &pptx.GradientSpec{Stops: []pptx.GradientStopSpec{
			{Position: 0, Color: pptx.ColorSpec{RGB: "1F4E79"}},
			{Position: 100000, Color: pptx.ColorSpec{RGB: "DDEBF7"}},
		}},
	}}); err != nil {
		return nil, err
	}
	layouts, _ := p.Layouts()
	if err := layouts[2].SetBackground(context.Background(), pptx.BackgroundSpec{FollowMaster: true}); err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layouts[2])
	if err != nil {
		return nil, err
	}
	setPlaceholder(s, "title", 0, "Master + layout background")
	setPlaceholder(s, "obj", 1, "Slide background follows master unless overridden")
	if err := s.SetBackground(context.Background(), pptx.BackgroundSpec{Image: &pptx.BackgroundImage{Source: pptx.BytesMedia(solidPNG(128, 72, 220, 230, 242), "image/png")}}); err != nil {
		return nil, err
	}
	return p, nil
}

func imageDeck() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout(p, "Blank"))
	if err != nil {
		return nil, err
	}
	if _, err := s.AddPicture(context.Background(), pptx.BytesMedia(solidPNG(120, 80, 68, 114, 196), "image/png"), pptx.PictureSpec{
		X: 838860, Y: 457200, Width: 3200000, Height: 1800000, Fit: pptx.FitStretch,
		Crop: &pptx.Crop{Left: 5000, Top: 5000, Right: 15000, Bottom: 15000},
	}); err != nil {
		return nil, err
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80"><rect width="120" height="80" fill="#ED7D31"/><circle cx="60" cy="40" r="28" fill="#FFFFFF"/></svg>`)
	if _, err := s.AddPictureWithSVG(context.Background(), pptx.SVGPictureSpec{
		SVG: svg, Fallback: solidPNG(120, 80, 237, 125, 49), X: 4600000, Y: 457200, Width: 3000000, Height: 2000000, Fit: pptx.FitStretch,
	}); err != nil {
		return nil, err
	}
	// GIF/BMP/TIFF 格式矩阵（EMF/WMF 仅探测，见 release notes）。
	if _, err := s.AddPicture(context.Background(), pptx.BytesMedia(solidGIF(80, 60, 112, 173, 71), "image/gif"), pptx.PictureSpec{
		X: 838860, Y: 2800000, Width: 1400000, Height: 1000000, Fit: pptx.FitStretch,
	}); err != nil {
		return nil, err
	}
	if _, err := s.AddPicture(context.Background(), pptx.BytesMedia(solidBMP(80, 60, 255, 192, 0), "image/bmp"), pptx.PictureSpec{
		X: 2500000, Y: 2800000, Width: 1400000, Height: 1000000, Fit: pptx.FitStretch,
	}); err != nil {
		return nil, err
	}
	if _, err := s.AddPicture(context.Background(), pptx.BytesMedia(solidTIFF(80, 60, 237, 125, 49), "image/tiff"), pptx.PictureSpec{
		X: 4100000, Y: 2800000, Width: 1400000, Height: 1000000, Fit: pptx.FitStretch,
	}); err != nil {
		return nil, err
	}
	return p, nil
}

func themeLayoutDeck() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	theme, err := p.Theme()
	if err != nil {
		return nil, err
	}
	if err := theme.SetFonts(pptx.ThemeFonts{
		Major: pptx.ThemeFontSlots{Latin: "Aptos Display", EastAsian: "Microsoft YaHei"},
		Minor: pptx.ThemeFontSlots{Latin: "Aptos", EastAsian: "Microsoft YaHei"},
	}); err != nil {
		return nil, err
	}
	if err := theme.SetColors(pptx.ThemeColors{Accent1: pptx.ColorSpec{RGB: "0070C0"}, Accent2: pptx.ColorSpec{RGB: "ED7D31"}}); err != nil {
		return nil, err
	}
	m, err := p.Master(0)
	if err != nil {
		return nil, err
	}
	layout, err := m.AddLayout(pptx.LayoutSpec{
		Name: "v2.3 Theme Layout",
		Placeholders: []pptx.PlaceholderSpec{
			{Kind: "title", Rect: pptx.Rect{X: 838860, Y: 457200, W: 10616880, H: 1141200}},
			{Kind: "obj", Index: 1, Rect: pptx.Rect{X: 838860, Y: 1825920, W: 10616880, H: 4115880}},
		},
		Background: &pptx.FillSpec{Kind: pptx.FillSolid, Color: pptx.ColorSpec{RGB: "F7F7F7"}},
	})
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout)
	if err != nil {
		return nil, err
	}
	setPlaceholder(s, "title", 0, "Theme fonts + new layout")
	setPlaceholder(s, "obj", 1, "Theme major/minor fonts and accent colors applied")
	return p, nil
}

func batchMediaDeck() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout(p, "Blank"))
	if err != nil {
		return nil, err
	}
	b, err := s.NewBatch()
	if err != nil {
		return nil, err
	}
	if _, err := b.AddTextBox(pptx.TextBoxSpec{X: 838860, Y: 457200, Width: 4000000, Height: 700000, Text: "Batch media + chart"}); err != nil {
		return nil, err
	}
	if _, err := b.AddPicture(context.Background(), pptx.BytesMedia(solidPNG(80, 60, 112, 173, 71), "image/png"), pptx.PictureSpec{
		X: 838860, Y: 1400000, Width: 1600000, Height: 1200000, Fit: pptx.FitStretch,
	}); err != nil {
		return nil, err
	}
	if _, err := b.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBar, Title: "Batch chart", Categories: []string{"A", "B", "C"},
		Series: []pptx.ChartSeries{{Name: "S1", Values: []float64{1, 2, 3}}},
		X:      2800000, Y: 1400000, Width: 5000000, Height: 3000000,
	}); err != nil {
		return nil, err
	}
	if err := b.Commit(); err != nil {
		return nil, err
	}
	return p, nil
}

func layout(p *pptx.Presentation, name string) *pptx.LayoutRef {
	layouts, err := p.Layouts()
	if err != nil {
		panic(err)
	}
	for _, l := range layouts {
		if l.Name() == name {
			return l
		}
	}
	panic("layout not found: " + name)
}

func setPlaceholder(s *pptx.Slide, typ string, idx uint32, text string) {
	ph, err := s.Placeholders()
	if err != nil {
		panic(err)
	}
	for _, x := range ph {
		if x.Type != typ || x.Index != idx {
			continue
		}
		box, ok := x.Shape.(*pptx.AutoShape)
		if !ok {
			panic("placeholder is not AutoShape")
		}
		tf, err := box.TextFrame()
		if err != nil {
			panic(err)
		}
		if err := tf.SetPlainText(text); err != nil {
			panic(err)
		}
		return
	}
	panic(fmt.Sprintf("placeholder %s/%d not found", typ, idx))
}

func solidPNG(w, h int, r, g, b uint8) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func solidGIF(w, h int, r, g, b uint8) []byte {
	pal := color.Palette{color.NRGBA{R: r, G: g, B: b, A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}}
	img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	var buf bytes.Buffer
	if err := gif.Encode(&buf, img, nil); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func solidBMP(w, h int, r, g, b uint8) []byte {
	row := (w*3 + 3) &^ 3
	dataSize := row * h
	buf := make([]byte, 54+dataSize)
	copy(buf, "BM")
	binary.LittleEndian.PutUint32(buf[2:6], uint32(len(buf)))
	binary.LittleEndian.PutUint32(buf[10:14], 54)
	binary.LittleEndian.PutUint32(buf[14:18], 40)
	binary.LittleEndian.PutUint32(buf[18:22], uint32(w))
	binary.LittleEndian.PutUint32(buf[22:26], uint32(h))
	binary.LittleEndian.PutUint16(buf[26:28], 1)
	binary.LittleEndian.PutUint16(buf[28:30], 24)
	binary.LittleEndian.PutUint32(buf[34:38], uint32(dataSize))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := 54 + (h-1-y)*row + x*3
			buf[off] = b
			buf[off+1] = g
			buf[off+2] = r
		}
	}
	return buf
}

func solidTIFF(w, h int, r, g, b uint8) []byte {
	ifdOffset := 8
	entries := 10
	ifdSize := 2 + entries*12 + 4
	bitsOffset := ifdOffset + ifdSize
	dataOffset := bitsOffset + 6
	dataSize := w * h * 3
	buf := make([]byte, dataOffset+dataSize)
	copy(buf, []byte{'I', 'I', 42, 0})
	binary.LittleEndian.PutUint32(buf[4:8], uint32(ifdOffset))
	binary.LittleEndian.PutUint16(buf[ifdOffset:ifdOffset+2], uint16(entries))
	pos := ifdOffset + 2
	putEntry := func(tag, typ uint16, count uint32, value uint32) {
		binary.LittleEndian.PutUint16(buf[pos:pos+2], tag)
		binary.LittleEndian.PutUint16(buf[pos+2:pos+4], typ)
		binary.LittleEndian.PutUint32(buf[pos+4:pos+8], count)
		binary.LittleEndian.PutUint32(buf[pos+8:pos+12], value)
		pos += 12
	}
	putEntry(256, 4, 1, uint32(w))
	putEntry(257, 4, 1, uint32(h))
	putEntry(258, 3, 3, uint32(bitsOffset))
	putEntry(259, 3, 1, 1)
	putEntry(262, 3, 1, 2)
	putEntry(273, 4, 1, uint32(dataOffset))
	putEntry(277, 3, 1, 3)
	putEntry(278, 4, 1, uint32(h))
	putEntry(279, 4, 1, uint32(dataSize))
	putEntry(284, 3, 1, 1)
	binary.LittleEndian.PutUint32(buf[pos:pos+4], 0)
	for i := 0; i < 3; i++ {
		binary.LittleEndian.PutUint16(buf[bitsOffset+i*2:bitsOffset+i*2+2], 8)
	}
	for i := 0; i < w*h; i++ {
		buf[dataOffset+i*3] = r
		buf[dataOffset+i*3+1] = g
		buf[dataOffset+i*3+2] = b
	}
	return buf
}
