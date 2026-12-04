// Command gen_generation 生成 v2.2 生成基线三客户端验证 fixtures。
//
// 用法（仓库根）：
//
//	go run ./scripts/gen_generation -out .l3-output/generation
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/F31/go-pptx/v2/pptx"
)

func main() {
	out := flag.String("out", ".l3-output/generation", "output directory (Linux path)")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "gen_generation:", err)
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
		{"01-new.pptx", newDeck},
		{"02-title-slide.pptx", titleSlide},
		{"03-title-and-content.pptx", titleAndContent},
		{"04-two-content.pptx", twoContent},
		{"05-batch.pptx", batchDeck},
		{"06-custom-size.pptx", customSize},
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

func newDeck() (*pptx.Presentation, error) {
	return pptx.New()
}

func titleSlide() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout(p, "Title Slide"))
	if err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "ctrTitle", 0, "v2.2 Title Slide"); err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "subTitle", 1, "占位符克隆 · 三客户端金样"); err != nil {
		return nil, err
	}
	return p, nil
}

func titleAndContent() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout(p, "Title and Content"))
	if err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "title", 0, "Title and Content"); err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "obj", 1, "Body placeholder\n第二行正文"); err != nil {
		return nil, err
	}
	// 在正文占位符上追加带项目符号与对齐的段落，覆盖 v2.2 富文本创建。
	ph, err := s.Placeholders()
	if err != nil {
		return nil, err
	}
	for _, x := range ph {
		if x.Type != "obj" {
			continue
		}
		box, ok := x.Shape.(*pptx.AutoShape)
		if !ok {
			continue
		}
		tf, err := box.TextFrame()
		if err != nil {
			return nil, err
		}
		if _, err := tf.AddParagraph(pptx.ParagraphSpec{
			Align:  "ctr",
			Level:  1,
			Bullet: &pptx.Bullet{Kind: pptx.BulletChar, Char: "•"},
			Runs: []pptx.RunSpec{
				{Text: "bold ", Style: pptx.FontStyle{Bold: pptx.NewOptional(true)}},
				{Text: "normal", Style: pptx.FontStyle{Italic: pptx.NewOptional(true)}},
			},
		}); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func twoContent() (*pptx.Presentation, error) {
	p, err := pptx.New()
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout(p, "Two Content"))
	if err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "title", 0, "Two Content"); err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "obj", 1, "左侧内容"); err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "obj", 2, "右侧内容"); err != nil {
		return nil, err
	}
	return p, nil
}

func batchDeck() (*pptx.Presentation, error) {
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
	if _, err := b.AddTextBox(pptx.TextBoxSpec{
		X: 838860, Y: 457200, Width: 5300000, Height: 700000, Text: "Batch TextBox",
		Body: pptx.BodyProps{
			MarginLeft: pptx.NewOptional(pptx.EMU(91440)),
			Anchor:     pptx.NewOptional("ctr"),
			AutoFit:    pptx.NewOptional("none"),
		},
	}); err != nil {
		return nil, err
	}
	if _, err := b.AddAutoShape(pptx.AutoShapeSpec{
		X: 838860, Y: 1400000, Width: 2400000, Height: 900000, Geometry: "roundRect", Text: "AutoShape",
	}); err != nil {
		return nil, err
	}
	if _, err := b.AddTable(context.Background(), pptx.TableSpec{
		X: 838860, Y: 2500000, Width: 5000000, Height: 1800000,
		Rows: [][]string{{"A", "B", "C"}, {"1", "2", "3"}, {"x", "y", "z"}},
	}); err != nil {
		return nil, err
	}
	if err := b.Commit(); err != nil {
		return nil, err
	}
	return p, nil
}

func customSize() (*pptx.Presentation, error) {
	p, err := pptx.New(pptx.WithSlideSize(pptx.SlideSize{Width: 9144000, Height: 6858000}))
	if err != nil {
		return nil, err
	}
	s, err := p.AddSlideWithPlaceholders(layout(p, "Title Slide"))
	if err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "ctrTitle", 0, "4:3 Custom Size"); err != nil {
		return nil, err
	}
	if err := setPlaceholder(s, "subTitle", 1, "9144000 x 6858000 EMU"); err != nil {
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

func setPlaceholder(s *pptx.Slide, typ string, idx uint32, text string) error {
	ph, err := s.Placeholders()
	if err != nil {
		return err
	}
	for _, x := range ph {
		if x.Type != typ || x.Index != idx {
			continue
		}
		box, ok := x.Shape.(*pptx.AutoShape)
		if !ok {
			return fmt.Errorf("placeholder %s/%d is %T", typ, idx, x.Shape)
		}
		tf, err := box.TextFrame()
		if err != nil {
			return err
		}
		return tf.SetPlainText(text)
	}
	return fmt.Errorf("placeholder %s/%d not found", typ, idx)
}
