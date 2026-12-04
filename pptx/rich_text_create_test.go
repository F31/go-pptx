package pptx

import (
	"errors"
	"strings"
	"testing"
)

func TestAddTextBox_BodyPropsRoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	body := BodyProps{
		MarginLeft:   NewOptional(EMU(50800)),
		MarginTop:    NewOptional(EMU(25400)),
		MarginRight:  NewOptional(EMU(38100)),
		MarginBottom: NewOptional(EMU(12700)),
		Anchor:       NewOptional("ctr"),
		Wrap:         NewOptional("none"),
		AutoFit:      NewOptional("shrink"),
	}
	box, err := s.AddTextBox(TextBoxSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000, Text: "hello", Body: body,
	})
	if err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	tf, err := box.TextFrame()
	if err != nil {
		t.Fatalf("TextFrame: %v", err)
	}
	got, err := tf.BodyProps()
	if err != nil {
		t.Fatalf("BodyProps: %v", err)
	}
	if got.MarginLeft.Value != 50800 || got.MarginTop.Value != 25400 ||
		got.MarginRight.Value != 38100 || got.MarginBottom.Value != 12700 {
		t.Fatalf("margins = %+v", got)
	}
	if !got.Anchor.Set || got.Anchor.Value != "ctr" || !got.Wrap.Set || got.Wrap.Value != "none" {
		t.Fatalf("anchor/wrap = %+v / %+v", got.Anchor, got.Wrap)
	}
	if !got.AutoFit.Set || got.AutoFit.Value != "shrink" {
		t.Fatalf("autofit = %+v", got.AutoFit)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	xml := string(raw)
	for _, want := range []string{`lIns="50800"`, `tIns="25400"`, `rIns="38100"`, `bIns="12700"`, `anchor="ctr"`, `wrap="none"`, `<a:normAutofit/>`} {
		if !strings.Contains(xml, want) {
			t.Errorf("XML missing %q", want)
		}
	}
}

func TestAddTextBox_InvalidBodyProps(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	_, err := s.AddTextBox(TextBoxSpec{
		X: 0, Y: 0, Width: 1000000, Height: 500000,
		Body: BodyProps{Anchor: NewOptional("bogus")},
	})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid anchor err = %v, want ErrInvalidArgument", err)
	}
}

func TestAddParagraph_RichFormatting(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	box, err := s.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 3000000, Height: 1500000})
	if err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	tf, err := box.TextFrame()
	if err != nil {
		t.Fatalf("TextFrame: %v", err)
	}
	para, err := tf.AddParagraph(ParagraphSpec{
		Align:       "ctr",
		Level:       1,
		Indent:      -12700,
		MarginLeft:  25400,
		LineSpacing: &Spacing{Kind: "pct", Value: 150000},
		SpaceBefore: &Spacing{Kind: "pts", Value: 1200},
		Bullet:      &Bullet{Kind: BulletChar, Char: "•", Font: "Arial"},
		Runs: []RunSpec{
			{Text: "bold", Style: FontStyle{Bold: NewOptional(true)}},
			{Text: " normal", Style: FontStyle{Italic: NewOptional(true)}},
		},
	})
	if err != nil {
		t.Fatalf("AddParagraph: %v", err)
	}
	props, _, err := para.Props()
	if err != nil {
		t.Fatalf("Props: %v", err)
	}
	if props.Align != "ctr" || props.Level != 1 || props.Indent != -12700 || props.MarginLeft != 25400 {
		t.Fatalf("props = %+v", props)
	}
	if props.LineSpacing == nil || props.LineSpacing.Kind != "pct" || props.LineSpacing.Value != 150000 {
		t.Fatalf("line spacing = %+v", props.LineSpacing)
	}
	if props.SpaceBefore == nil || props.SpaceBefore.Kind != "pts" || props.SpaceBefore.Value != 1200 {
		t.Fatalf("space before = %+v", props.SpaceBefore)
	}
	if props.Bullet == nil || props.Bullet.Kind != BulletChar || props.Bullet.Char != "•" {
		t.Fatalf("bullet = %+v", props.Bullet)
	}
	runs, err := para.Runs()
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs = %d, %v", len(runs), err)
	}
	bold, err := runs[0].ExplicitFont()
	if err != nil || !bold.Bold.Set || !bold.Bold.Value {
		t.Fatalf("first run bold = %+v, %v", bold, err)
	}
	italic, err := runs[1].ExplicitFont()
	if err != nil || !italic.Italic.Set || !italic.Italic.Value {
		t.Fatalf("second run italic = %+v, %v", italic, err)
	}
}

func TestAddParagraph_RejectsUnsupportedBulletAndBadChars(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	box, err := s.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 1000000, Height: 500000})
	if err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	tf, err := box.TextFrame()
	if err != nil {
		t.Fatalf("TextFrame: %v", err)
	}
	if _, err := tf.AddParagraph(ParagraphSpec{Bullet: &Bullet{Kind: BulletBlip}}); !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("bullet blip err = %v, want ErrUnsupportedEdit", err)
	}
	if _, err := tf.AddParagraph(ParagraphSpec{Text: "a\x00b"}); err == nil {
		t.Fatal("control char should be rejected")
	}
}
