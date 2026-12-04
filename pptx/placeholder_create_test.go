package pptx

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func layoutByName(t *testing.T, p *Presentation, name string) *LayoutRef {
	t.Helper()
	layouts, err := p.Layouts()
	if err != nil {
		t.Fatalf("Layouts: %v", err)
	}
	for _, l := range layouts {
		if l.Name() == name {
			return l
		}
	}
	t.Fatalf("layout %q not found", name)
	return nil
}

func TestAddSlideWithPlaceholders_EditableTitleAndBody(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()

	s, err := p.AddSlideWithPlaceholders(layoutByName(t, p, "Title and Content"))
	if err != nil {
		t.Fatalf("AddSlideWithPlaceholders: %v", err)
	}
	ph, err := s.Placeholders()
	if err != nil {
		t.Fatalf("Placeholders: %v", err)
	}
	if len(ph) != 2 {
		t.Fatalf("placeholders = %d, want 2", len(ph))
	}
	var title, body *AutoShape
	for _, x := range ph {
		a, ok := x.Shape.(*AutoShape)
		if !ok {
			t.Fatalf("placeholder shape type %T", x.Shape)
		}
		switch x.Type {
		case "title":
			title = a
		case "obj":
			body = a
		}
	}
	if title == nil || body == nil {
		t.Fatalf("missing title/body: %+v", ph)
	}
	tf, err := title.TextFrame()
	if err != nil {
		t.Fatalf("title TextFrame: %v", err)
	}
	if err := tf.SetPlainText("Hello title"); err != nil {
		t.Fatalf("set title: %v", err)
	}
	btf, err := body.TextFrame()
	if err != nil {
		t.Fatalf("body TextFrame: %v", err)
	}
	if err := btf.SetPlainText("Body text"); err != nil {
		t.Fatalf("set body: %v", err)
	}

	var buf bytes.Buffer
	if _, err := p.Write(context.Background(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	path := filepath.Join(t.TempDir(), "out.pptx")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer reopened.Close()
	s2, err := reopened.Slide(0)
	if err != nil {
		t.Fatalf("Slide: %v", err)
	}
	ph2, err := s2.Placeholders()
	if err != nil {
		t.Fatalf("Placeholders reopen: %v", err)
	}
	if len(ph2) != 2 {
		t.Fatalf("reopened placeholders = %d", len(ph2))
	}
	for _, x := range ph2 {
		a := x.Shape.(*AutoShape)
		tf, err := a.TextFrame()
		if err != nil {
			t.Fatalf("reopen TextFrame: %v", err)
		}
		paras, err := tf.Paragraphs()
		if err != nil {
			t.Fatalf("reopen Paragraphs: %v", err)
		}
		text := ""
		for _, para := range paras {
			got, err := para.Text()
			if err != nil {
				t.Fatalf("reopen Paragraph.Text: %v", err)
			}
			text += got
		}
		switch x.Type {
		case "title":
			if text != "Hello title" {
				t.Errorf("title = %q", text)
			}
		case "obj":
			if text != "Body text" {
				t.Errorf("body = %q", text)
			}
		}
	}
}

func TestAddSlide_RemainsEmpty(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	s, err := p.AddSlide(layoutByName(t, p, "Title and Content"))
	if err != nil {
		t.Fatalf("AddSlide: %v", err)
	}
	ph, err := s.Placeholders()
	if err != nil {
		t.Fatalf("Placeholders: %v", err)
	}
	if len(ph) != 0 {
		t.Fatalf("AddSlide placeholders = %d, want 0", len(ph))
	}
}

func TestLatentPlaceholderTypesSkipped(t *testing.T) {
	for _, typ := range []string{"dt", "ftr", "sldNum"} {
		if !latentPlaceholder(typ) {
			t.Errorf("%q should be latent", typ)
		}
	}
	if latentPlaceholder("title") || latentPlaceholder("body") {
		t.Error("title/body should not be latent")
	}
}

func TestAddSlideWithPlaceholders_SkipsLatent(t *testing.T) {
	parts := map[string][]byte{}
	for k, v := range minimalTemplateParts() {
		parts[string(k)] = v
	}
	layout := string(parts["/ppt/slideLayouts/slideLayout3.xml"])
	// 在 spTree 末尾追加 date/footer/slide-number 三个 latent 占位符。
	extra := `<p:sp><p:nvSpPr><p:cNvPr id="9" name="Date"/><p:cNvSpPr/><p:nvPr><p:ph type="dt" idx="10"/></p:nvPr></p:nvSpPr><p:spPr/><p:txBody><a:bodyPr/><a:p/></p:txBody></p:sp>` +
		`<p:sp><p:nvSpPr><p:cNvPr id="10" name="Footer"/><p:cNvSpPr/><p:nvPr><p:ph type="ftr" idx="11"/></p:nvPr></p:nvSpPr><p:spPr/><p:txBody><a:bodyPr/><a:p/></p:txBody></p:sp>` +
		`<p:sp><p:nvSpPr><p:cNvPr id="11" name="Slide Number"/><p:cNvSpPr/><p:nvPr><p:ph type="sldNum" idx="12"/></p:nvPr></p:nvSpPr><p:spPr/><p:txBody><a:bodyPr/><a:p/></p:txBody></p:sp>`
	at := strings.Index(layout, "</p:spTree>")
	if at < 0 {
		t.Fatal("fixture layout missing spTree close")
	}
	layout = layout[:at] + extra + layout[at:]
	parts["/ppt/slideLayouts/slideLayout3.xml"] = []byte(layout)

	p, err := New(WithNewTemplate(parts))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	s, err := p.AddSlideWithPlaceholders(layoutByName(t, p, "Title and Content"))
	if err != nil {
		t.Fatalf("AddSlideWithPlaceholders: %v", err)
	}
	ph, err := s.Placeholders()
	if err != nil {
		t.Fatalf("Placeholders: %v", err)
	}
	if len(ph) != 2 {
		t.Fatalf("placeholders = %d, want 2 (latent excluded)", len(ph))
	}
	for _, x := range ph {
		if x.Type == "dt" || x.Type == "ftr" || x.Type == "sldNum" {
			t.Fatalf("latent placeholder cloned: %+v", x)
		}
	}
}

func TestStandardLayoutsAreUsable(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	layouts, err := p.Layouts()
	if err != nil {
		t.Fatalf("Layouts: %v", err)
	}
	for _, layout := range layouts {
		s, err := p.AddSlideWithPlaceholders(layout)
		if err != nil {
			t.Fatalf("AddSlideWithPlaceholders(%s): %v", layout.Name(), err)
		}
		if layout.Name() != "Blank" {
			ph, err := s.Placeholders()
			if err != nil || len(ph) == 0 {
				t.Fatalf("%s placeholders = %d, %v", layout.Name(), len(ph), err)
			}
		}
	}
	if rep := p.Validate(context.Background()); rep.HasErrors() {
		t.Fatalf("Validate: %+v", rep.Diagnostics)
	}
}
