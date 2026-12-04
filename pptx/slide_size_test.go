package pptx

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/F31/go-pptx/v2/internal/opc"
)

func TestSlideSize_DefaultAndCustom(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	got, err := p.SlideSize()
	if err != nil {
		t.Fatalf("SlideSize: %v", err)
	}
	if got.Width != 12192000 || got.Height != 6858000 {
		t.Fatalf("default size = %v", got)
	}

	custom := SlideSize{Width: 9144000, Height: 6858000}
	p2, err := New(WithSlideSize(custom))
	if err != nil {
		t.Fatalf("New custom: %v", err)
	}
	defer p2.Close()
	got2, err := p2.SlideSize()
	if err != nil {
		t.Fatalf("SlideSize custom: %v", err)
	}
	if got2 != custom {
		t.Fatalf("custom size = %v, want %v", got2, custom)
	}
	var buf bytes.Buffer
	if _, err := p2.Write(context.Background(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	reopened, err := OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	defer reopened.Close()
	got3, err := reopened.SlideSize()
	if err != nil || got3 != custom {
		t.Fatalf("reopen size = %v, %v", got3, err)
	}
}

func TestSlideSize_RejectsInvalidAndNonEmpty(t *testing.T) {
	if _, err := New(WithSlideSize(SlideSize{Width: 100, Height: 6858000})); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("small size err = %v, want ErrOutOfRange", err)
	}
	if _, err := New(WithSlideSize(SlideSize{Width: 12192000, Height: 0})); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("zero height err = %v, want ErrOutOfRange", err)
	}

	// 自定义模板带已有页面时，创建期尺寸变更应被拒绝。
	parts := minimalTemplateParts()
	parts["/ppt/presentation.xml"] = []byte(xmlDecl +
		`<p:presentation xmlns:r="` + nsOfficeDocument + `" xmlns:p="` + nsPresentationML + `">` +
		`<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>` +
		`<p:sldIdLst><p:sldId id="256" r:id="rIdS1"/></p:sldIdLst>` +
		`<p:sldSz cx="12192000" cy="6858000"/><p:notesSz cx="6858000" cy="9144000"/>` +
		`</p:presentation>`)
	parts["/ppt/_rels/presentation.xml.rels"] = []byte(xmlDecl +
		`<Relationships xmlns="` + nsPkgRels + `">` +
		`<Relationship Id="rId1" Type="` + opc.RelSlideMaster + `" Target="slideMasters/slideMaster1.xml"/>` +
		`<Relationship Id="rIdS1" Type="` + opc.RelSlide + `" Target="slides/slide1.xml"/>` +
		`</Relationships>`)
	parts["/ppt/slides/slide1.xml"] = []byte(xmlDecl +
		`<p:sld xmlns:a="` + nsDrawingML + `" xmlns:r="` + nsOfficeDocument + `" xmlns:p="` + nsPresentationML + `">` +
		`<p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/></p:spTree></p:cSld></p:sld>`)
	parts["/ppt/slides/_rels/slide1.xml.rels"] = []byte(xmlDecl +
		`<Relationships xmlns="` + nsPkgRels + `">` +
		`<Relationship Id="rId1" Type="` + opc.RelSlideLayout + `" Target="../slideLayouts/slideLayout1.xml"/>` +
		`</Relationships>`)
	parts["/[Content_Types].xml"] = append(parts["/[Content_Types].xml"][:len(parts["/[Content_Types].xml"])-len("</Types>")],
		[]byte(`<Override PartName="/ppt/slides/slide1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/></Types>`)...)
	if _, err := New(WithNewTemplate(toStringMap(parts)), WithSlideSize(SlideSize{Width: 9144000, Height: 6858000})); !errors.Is(err, ErrUnsupportedEdit) {
		t.Fatalf("non-empty resize err = %v, want ErrUnsupportedEdit", err)
	}
}

func toStringMap(in map[opc.PartName][]byte) map[string][]byte {
	out := make(map[string][]byte, len(in))
	for k, v := range in {
		out[string(k)] = v
	}
	return out
}
