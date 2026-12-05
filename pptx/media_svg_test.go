package pptx

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAddPictureWithSVG(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><rect width="20" height="10" fill="red"/></svg>`)
	pic, err := s.AddPictureWithSVG(context.Background(), SVGPictureSpec{
		SVG: svg, Fallback: testPNG(20, 10, 255), X: 0, Y: 0, Width: 200000, Height: 100000, Fit: FitStretch,
	})
	if err != nil {
		t.Fatalf("AddPictureWithSVG: %v", err)
	}
	if pic == nil {
		t.Fatal("nil picture")
	}
	if n := len(mediaParts(p)); n != 2 {
		t.Fatalf("media parts = %d, want 2 (fallback+svg)", n)
	}
	raw, _ := p.partBytes(s.part)
	if !strings.Contains(string(raw), "svgBlip") || !strings.Contains(string(raw), svgBlipExtURI) {
		t.Fatalf("SVG extension missing")
	}
	rels, ok, err := p.relsOf(s.part)
	if err != nil || !ok {
		t.Fatalf("rels: %v %v", err, ok)
	}
	imgRels := 0
	for _, r := range rels {
		if r.Type == relImage {
			imgRels++
		}
	}
	if imgRels != 2 {
		t.Fatalf("image rels = %d, want 2", imgRels)
	}
	// 重新打开后形状仍可定位。
	var buf bytes.Buffer
	if _, err := p.Write(context.Background(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	newP, err := OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	defer newP.Close()
	shapes, err := SlidesOf(t, newP)[0].Shapes()
	if err != nil || len(shapes) != 1 {
		t.Fatalf("shapes = %d, %v", len(shapes), err)
	}
	if shapes[0].Kind() != ShapePicture {
		t.Fatalf("shape kind = %s", shapes[0].Kind())
	}
}

func TestAddPictureWithSVG_RejectsUnsafeAndMissingFallback(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	base := SVGPictureSpec{Fallback: testPNG(2, 2, 0), Width: 100000, Height: 100000, Fit: FitStretch}
	cases := []string{
		`<svg><script>alert(1)</script></svg>`,
		`<svg><foreignObject/></svg>`,
		`<svg><image href="https://evil/x.png"/></svg>`,
		`<svg><image xlink:href="file:///etc/passwd"/></svg>`,
	}
	for _, svg := range cases {
		base.SVG = []byte(svg)
		if _, err := s.AddPictureWithSVG(context.Background(), base); !errors.Is(err, ErrValidationFailed) {
			t.Errorf("unsafe SVG %q err = %v", svg, err)
		}
	}
	base.SVG = []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)
	base.Fallback = nil
	if _, err := s.AddPictureWithSVG(context.Background(), base); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("missing fallback err = %v", err)
	}
}

func TestAddPicture_ExplicitCrop(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	pic, err := s.AddPicture(context.Background(), BytesMedia(testPNG(100, 50, 0), "image/png"), PictureSpec{
		X: 0, Y: 0, Width: 500000, Height: 250000, Fit: FitStretch,
		Crop: &Crop{Left: 10000, Top: 20000, Right: 30000, Bottom: 5000},
	})
	if err != nil {
		t.Fatalf("AddPicture crop: %v", err)
	}
	_ = pic
	raw, _ := p.partBytes(s.part)
	if !strings.Contains(string(raw), `srcRect l="10000" t="20000" r="30000" b="5000"`) {
		t.Fatalf("crop srcRect missing")
	}
	if _, err := s.AddPicture(context.Background(), BytesMedia(testPNG(10, 10, 0), "image/png"), PictureSpec{
		Crop: &Crop{Left: 60000, Right: 50000},
	}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid crop err = %v", err)
	}
	if _, err := s.AddPicture(context.Background(), BytesMedia(testPNG(10, 10, 0), "image/png"), PictureSpec{
		Fit: FitCover, Crop: &Crop{Left: 10000},
	}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("crop+cover err = %v", err)
	}
}

func TestAddPictureWithSVG_ErrorBranches(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	if _, err := s.AddPictureWithSVG(context.Background(), SVGPictureSpec{Fallback: testPNG(2, 2, 0)}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("missing svg err = %v", err)
	}
	if _, err := s.AddPictureWithSVG(context.Background(), SVGPictureSpec{
		SVG: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), Fallback: []byte("junk"),
	}); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("bad fallback err = %v", err)
	}
	large := make([]byte, MaxSVGBytes+1)
	if _, err := s.AddPictureWithSVG(context.Background(), SVGPictureSpec{SVG: large, Fallback: testPNG(2, 2, 0)}); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("large svg err = %v", err)
	}
	for _, bad := range []string{"<svg onclick=x/>", `<svg><image href="ftp://x"/></svg>`, `<svg><image xlink:href='file:///x'/></svg>`, `<svg onerror=x/>`} {
		if _, err := s.AddPictureWithSVG(context.Background(), SVGPictureSpec{SVG: []byte(bad), Fallback: testPNG(2, 2, 0)}); !errors.Is(err, ErrValidationFailed) {
			t.Errorf("unsafe %q err = %v", bad, err)
		}
	}
}
