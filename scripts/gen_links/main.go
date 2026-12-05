// Command gen_links 生成 v2.4 超链接与自定义几何验证样本。
//
// 用法（仓库根）：
//
//	go run ./scripts/gen_links -out .l3-output/links
package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/F31/go-pptx/v2/pptx"
)

func main() {
	out := ".l3-output/links"
	if len(os.Args) == 3 && os.Args[1] == "-out" {
		out = os.Args[2]
	}
	if err := run(out); err != nil {
		fmt.Fprintln(os.Stderr, "gen_links:", err)
		os.Exit(1)
	}
}

func run(out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	p, err := pptx.New()
	if err != nil {
		return err
	}
	defer p.Close()
	layouts, err := p.Layouts()
	if err != nil {
		return err
	}
	s1, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	s2, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	shape, err := s1.AddAutoShape(pptx.AutoShapeSpec{X: 838860, Y: 457200, Width: 3200000, Height: 1200000, Geometry: "roundRect", Text: "Open example.com"})
	if err != nil {
		return err
	}
	if err := shape.SetLink(pptx.LinkSpec{URL: "https://example.com", Tooltip: "external link"}); err != nil {
		return err
	}
	if err := shape.SetShadow(pptx.ShadowSpec{BlurRadius: 40000, Distance: 20000, Direction: 2700000, Color: pptx.ColorSpec{RGB: "000000"}, Alpha: pptx.NewOptional(0.45), Align: "ctr"}); err != nil {
		return err
	}
	box, err := s1.AddTextBox(pptx.TextBoxSpec{X: 838860, Y: 2000000, Width: 3200000, Height: 800000, Text: "Jump to slide 2"})
	if err != nil {
		return err
	}
	tf, err := box.TextFrame()
	if err != nil {
		return err
	}
	paras, err := tf.Paragraphs()
	if err != nil || len(paras) == 0 {
		return fmt.Errorf("no paragraphs: %w", err)
	}
	runs, err := paras[0].Runs()
	if err != nil || len(runs) == 0 {
		return fmt.Errorf("no runs: %w", err)
	}
	if err := runs[0].SetLink(pptx.LinkSpec{SlideID: s2.ID(), Tooltip: "internal link"}); err != nil {
		return err
	}
	if err := box.SetSoftEdge(pptx.SoftEdgeSpec{Radius: 20000}); err != nil {
		return err
	}
	g1, err := s1.AddAutoShape(pptx.AutoShapeSpec{X: 300000, Y: 3400000, Width: 700000, Height: 500000, Geometry: "rect", Text: "g1"})
	if err != nil {
		return err
	}
	g2, err := s1.AddAutoShape(pptx.AutoShapeSpec{X: 1200000, Y: 3600000, Width: 700000, Height: 500000, Geometry: "ellipse", Text: "g2"})
	if err != nil {
		return err
	}
	if err := g1.SetBlur(pptx.BlurSpec{Radius: 12000, Grow: true}); err != nil {
		return err
	}
	if _, err := s1.AddFreeform(pptx.FreeformSpec{
		Points: []pptx.Point{{X: 1000000, Y: 5200000}, {X: 1800000, Y: 5200000}, {X: 1400000, Y: 5800000}},
		Close:  true, Text: "freeform",
	}); err != nil {
		return err
	}
	if _, err := s1.AddFreeform(pptx.FreeformSpec{
		Points: []pptx.Point{{X: 2200000, Y: 5200000}, {X: 2600000, Y: 4900000}, {X: 3000000, Y: 5500000}, {X: 3400000, Y: 5100000}},
		Smooth: true, Close: true, Tension: 0.65, SimplifyTolerance: 1500, Text: "smooth",
	}); err != nil {
		return err
	}
	if _, err := s1.AddFreeform(pptx.FreeformSpec{
		Points:       []pptx.Point{{X: 3600000, Y: 5200000}, {X: 4000000, Y: 5150000}, {X: 4400000, Y: 5350000}, {X: 4800000, Y: 5150000}, {X: 5200000, Y: 5350000}, {X: 5600000, Y: 5200000}},
		LeastSquares: true, Text: "least squares",
	}); err != nil {
		return err
	}
	if _, err := s1.AddTable(context.Background(), pptx.TableSpec{
		X: 300000, Y: 6000000, Width: 4800000, Height: 650000,
		FirstRow: true, BandRow: true,
		StyleID: "{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}",
		Cells: []pptx.CellSpec{
			{Row: 0, Col: 0, Text: "TlToBr", Borders: pptx.CellBordersSpec{TlToBr: &pptx.BorderSpec{Width: 12700, Color: pptx.ColorSpec{RGB: "C00000"}}}},
			{Row: 0, Col: 1, Text: "BlToTr", Borders: pptx.CellBordersSpec{BlToTr: &pptx.BorderSpec{Width: 12700, Color: pptx.ColorSpec{RGB: "0070C0"}}}},
			{Row: 1, Col: 0, Text: "style"},
			{Row: 1, Col: 1, Text: "grid"},
		},
	}); err != nil {
		return err
	}
	avA, err := s1.AddAutoShape(pptx.AutoShapeSpec{X: 8000000, Y: 1000000, Width: 600000, Height: 600000, Geometry: "rect", Text: "A"})
	if err != nil {
		return err
	}
	avB, err := s1.AddAutoShape(pptx.AutoShapeSpec{X: 10400000, Y: 1000000, Width: 600000, Height: 600000, Geometry: "rect", Text: "B"})
	if err != nil {
		return err
	}
	if err := avA.SetInnerShadow(pptx.InnerShadowSpec{BlurRadius: 20000, Distance: 10000, Direction: 2700000, Color: pptx.ColorSpec{RGB: "000000"}, Alpha: pptx.NewOptional(0.6)}); err != nil {
		return err
	}
	if err := avB.SetFillOverlay(pptx.FillOverlaySpec{Color: pptx.ColorSpec{Scheme: "accent2"}, Alpha: pptx.NewOptional(0.3), Blend: "mult"}); err != nil {
		return err
	}
	if _, err := s1.AddConnector(pptx.ConnectorSpec{
		AutoRoute: true, UseSites: true,
		StartShapeID: avA.ID(), StartSite: 0, EndShapeID: avB.ID(), EndSite: 1,
		Geometry: "straightConnector1",
		Line:     &pptx.LineSpec{Width: 25400, Fill: &pptx.FillSpec{Kind: pptx.FillSolid, Color: pptx.ColorSpec{RGB: "C00000"}}},
	}); err != nil {
		return err
	}
	group, err := s1.AddGroup(pptx.GroupSpec{ShapeIDs: []pptx.ShapeID{g1.ID(), g2.ID()}, Name: "Grouped", AltText: "group sample"})
	if err != nil {
		return err
	}
	custom, err := s1.AddCustomShape(pptx.CustomShapeSpec{
		X: 4300000, Y: 1000000, Width: 3000000, Height: 2000000,
		Guides: []pptx.GeomGuide{{Name: "g1", Fmla: "val 50000"}},
		Paths: []pptx.GeomPath{{Commands: []pptx.PathCommand{
			{Kind: "moveTo", Points: []pptx.Point{{X: 0, Y: 0}}},
			{Kind: "lnTo", Points: []pptx.Point{{X: 3000000, Y: 0}}},
			{Kind: "arcTo", Points: []pptx.Point{{X: 3000000, Y: 2000000}}, WR: 1000000, HR: 1000000, StartAngle: 0, SwingAngle: 5400000},
			{Kind: "close"},
		}}},
		Text: "custGeom",
	})
	if err != nil {
		return err
	}
	if err := custom.SetReflection(pptx.ReflectionSpec{
		BlurRadius: 10000, StartOpacity: pptx.NewOptional(0.4), EndOpacity: pptx.NewOptional(0.1),
		StartPosition: pptx.NewOptional(0.2), EndPosition: pptx.NewOptional(0.9),
		Direction: 5400000, FadeDirection: 5400000, Align: "b", RotWithShape: pptx.NewOptional(false),
	}); err != nil {
		return err
	}
	if _, err := s1.AddConnector(pptx.ConnectorSpec{
		AutoRoute: true, Geometry: "straightConnector1",
		StartShapeID: group.ID(), StartSite: 0, EndShapeID: custom.ID(), EndSite: 0,
		Line: &pptx.LineSpec{Width: 25400, Fill: &pptx.FillSpec{Kind: pptx.FillSolid, Color: pptx.ColorSpec{RGB: "C00000"}}, TailEnd: &pptx.LineEnd{Type: "triangle", Width: "med", Length: "med"}},
	}); err != nil {
		return err
	}
	if err := s1.SetShapePosition(custom.ID(), 4300000, 1500000); err != nil {
		return err
	}
	pic, err := s1.AddPicture(context.Background(), pptx.BytesMedia(solidPNG(120, 80, 68, 114, 196), "image/png"), pptx.PictureSpec{
		X: 4300000, Y: 3800000, Width: 2500000, Height: 1600000, Fit: pptx.FitStretch,
	})
	if err != nil {
		return err
	}
	if err := pic.SetTransparency(35); err != nil {
		return err
	}
	if err := pic.SetGlow(pptx.GlowSpec{Radius: 30000, Color: pptx.ColorSpec{Scheme: "accent1"}, Alpha: pptx.NewOptional(0.5)}); err != nil {
		return err
	}
	if err := pic.SetCropGeometry([]pptx.GeomPath{{Commands: []pptx.PathCommand{
		{Kind: "moveTo", Points: []pptx.Point{{X: 0, Y: 0}}},
		{Kind: "lnTo", Points: []pptx.Point{{X: 2500000, Y: 0}}},
		{Kind: "lnTo", Points: []pptx.Point{{X: 0, Y: 1600000}}},
		{Kind: "close"},
	}}}); err != nil {
		return err
	}
	if _, err := s2.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartDoughnut, Title: "Doughnut",
		Categories: []string{"A", "B", "C"},
		Series:     []pptx.ChartSeries{{Name: "S1", Values: []float64{3, 5, 2}}},
		X:          838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s3, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s3.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartArea, Title: "Area + Line",
		Categories: []string{"A", "B", "C"},
		Series:     []pptx.ChartSeries{{Name: "area", Values: []float64{3, 5, 2}}},
		LineSeries: []pptx.ChartSeries{{Name: "line", Values: []float64{4, 4, 4}, DataLabel: &pptx.ChartDataLabel{Show: true, Position: "ctr"}, Style: &pptx.ChartSeriesStyle{Line: pptx.ChartColor{Scheme: "accent2"}, LineWidth: 25400}, Marker: &pptx.ChartMarker{Symbol: "diamond", Size: 9, Fill: pptx.ChartColor{Scheme: "accent2"}}}},
		X:          838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s4, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s4.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartRadar, Title: "Radar",
		Categories: []string{"A", "B", "C"},
		Series:     []pptx.ChartSeries{{Name: "S1", Values: []float64{3, 5, 2}}},
		X:          838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s5, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s5.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBar3D, Title: "Bar 3D",
		Categories: []string{"A", "B", "C"},
		Series:     []pptx.ChartSeries{{Name: "S1", Values: []float64{3, 5, 2}}},
		X:          838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s6, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s6.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartScatter, Title: "Scatter",
		Series: []pptx.ChartSeries{{Name: "S1", XValues: []float64{1, 2, 3, 4}, Values: []float64{2, 5, 1, 6}, Marker: &pptx.ChartMarker{Symbol: "circle", Size: 8, Fill: pptx.ChartColor{RGB: "FF0000"}}}},
		X:      838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s7, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s7.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBubble, Title: "Bubble", LegendFontSize: 12, LegendFontFamily: "Arial", LegendBorder: &pptx.ChartLegendBorder{Width: 25400, Color: "FF0000"}, LegendFill: &pptx.ChartLegendFill{Color: "FFFF00"},
		Series: []pptx.ChartSeries{{Name: "S1", XValues: []float64{1, 2, 3, 4}, Values: []float64{2, 5, 1, 6}, BubbleSizes: []float64{2, 3, 4, 2}}},
		X:      838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s8, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s8.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBar, TitleRuns: []pptx.ChartTitleRun{{Text: "Combo", Bold: true, Color: "C00000"}}, LegendPosition: "b", LegendHiddenSeries: []int{1}, LegendOverlay: true, Axes: &pptx.ChartAxisOptions{CategoryTitleRuns: []pptx.ChartTitleRun{{Text: "Q", Bold: true, Color: "0070C0", Size: 10, FontFamily: "Times New Roman"}, {Text: "uarter", Underline: "sng", SchemeColor: "accent1"}}, ValueTitle: "Revenue", TitleFontSize: 11, TitleFontFamily: "Arial", CategoryTitleFontSize: 10, CategoryTitleFontFamily: "Times New Roman", ValueTitleFontSize: 12, ValueTitleFontFamily: "Courier New", ValueTitleRotation: -90, ValueMajorGridlines: &pptx.ChartGridlines{Line: pptx.ChartColor{Scheme: "accent1"}, Width: 12700}, CategoryMajorGridlines: &pptx.ChartGridlines{Line: pptx.ChartColor{RGB: "D9D9D9"}}, ValueNumberFormat: "#,##0", CategoryNumberFormat: "@"}, LegendLayout: &pptx.ChartLegendLayout{X: 0.65, Y: 0.05, Width: 0.3, Height: 0.2},
		Categories: []string{"A", "B", "C"},
		Series:     []pptx.ChartSeries{{Name: "bars", Values: []float64{3, 5, 2}, DataLabel: &pptx.ChartDataLabel{Show: true, Position: "ctr"}, Style: &pptx.ChartSeriesStyle{Fill: pptx.ChartColor{RGB: "C00000"}, Line: pptx.ChartColor{RGB: "7F0000"}, LineWidth: 12700}}},
		LineSeries: []pptx.ChartSeries{{Name: "line", Values: []float64{4, 4, 4}, DataLabel: &pptx.ChartDataLabel{Show: true, Position: "ctr"}, Style: &pptx.ChartSeriesStyle{Line: pptx.ChartColor{Scheme: "accent2"}, LineWidth: 25400}, Marker: &pptx.ChartMarker{Symbol: "diamond", Size: 9, Fill: pptx.ChartColor{Scheme: "accent2"}}}},
		AreaSeries: []pptx.ChartSeries{{Name: "area", Values: []float64{2, 3, 1}, DataLabel: &pptx.ChartDataLabel{Show: true}, Style: &pptx.ChartSeriesStyle{Fill: pptx.ChartColor{Scheme: "accent3"}}}},
		X:          838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s9, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s9.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBar, Title: "Combo Secondary",
		Categories:    []string{"A", "B", "C"},
		Series:        []pptx.ChartSeries{{Name: "bars", Values: []float64{3, 5, 2}}},
		LineSeries:    []pptx.ChartSeries{{Name: "line", Values: []float64{40, 44, 41}}},
		SecondaryAxis: true,
		Axes:          &pptx.ChartAxisOptions{ValueTitle: "Amount", SecondaryValueTitle: "Rate", ValueTitleRotation: -90, SecondaryValueTitleRotation: -90, ValueTitleFontSize: 12, ValueTitleFontFamily: "Courier New", SecondaryValueTitleFontSize: 9, SecondaryValueTitleFontFamily: "Verdana", SecondaryCategoryTitle: "Right Cat"},
		X:             838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s10, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s10.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBar, Title: "Stacked", BarGrouping: "stacked",
		Categories: []string{"A", "B", "C"},
		Series:     []pptx.ChartSeries{{Name: "s1", Values: []float64{3, 5, 2}}, {Name: "s2", Values: []float64{2, 1, 4}}},
		X:          838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s11, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s11.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBar, Title: "Area Secondary",
		Categories:        []string{"A", "B", "C"},
		Series:            []pptx.ChartSeries{{Name: "bars", Values: []float64{3, 5, 2}}},
		AreaSeries:        []pptx.ChartSeries{{Name: "area", Values: []float64{40, 44, 41}}},
		AreaSecondaryAxis: true,
		X:                 838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s12, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s12.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartLine, Title: "Line Secondary",
		Categories:          []string{"A", "B", "C"},
		Series:              []pptx.ChartSeries{{Name: "left", Values: []float64{3, 5, 2}}},
		SecondaryLineSeries: []pptx.ChartSeries{{Name: "right", Values: []float64{40, 44, 41}}},
		Axes:                &pptx.ChartAxisOptions{ValueTitle: "Left", SecondaryValueTitle: "Right", SecondaryValueTitleRotation: -90},
		X:                   838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	s13, err := p.AddSlide(layouts[0])
	if err != nil {
		return err
	}
	if _, err := s13.AddChart(context.Background(), pptx.ChartSpec{
		Type: pptx.ChartBar, Title: "Bar Secondary",
		Categories:         []string{"A", "B", "C"},
		Series:             []pptx.ChartSeries{{Name: "left", Values: []float64{3, 5, 2}}},
		SecondaryBarSeries: []pptx.ChartSeries{{Name: "right", Values: []float64{40, 44, 41}, DataLabel: &pptx.ChartDataLabel{Show: true, Position: "ctr"}}},
		Axes:               &pptx.ChartAxisOptions{ValueTitle: "Left", SecondaryValueTitle: "Right", SecondaryValueTitleRotation: -90},
		X:                  838860, Y: 457200, Width: 5000000, Height: 3500000,
	}); err != nil {
		return err
	}
	path := filepath.Join(out, "01-links-custom.pptx")
	if _, err := p.Save(context.Background(), path, pptx.WithSaveOverwrite(true)); err != nil {
		return err
	}
	fmt.Println("wrote", path)
	return nil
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
