package pptx

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestPictureTransparency_RoundTrip(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	pic, err := s.AddPicture(context.Background(), BytesMedia(testPNG(20, 20, 90), "image/png"), PictureSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Fit: FitStretch})
	if err != nil {
		t.Fatalf("AddPicture: %v", err)
	}
	if got, err := pic.Transparency(); err != nil || got != 0 {
		t.Fatalf("default Transparency = %v, %v", got, err)
	}
	if err := pic.SetTransparency(40); err != nil {
		t.Fatalf("SetTransparency: %v", err)
	}
	got, err := pic.Transparency()
	if err != nil || math.Abs(got-40) > 1e-9 {
		t.Fatalf("Transparency = %v, %v", got, err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `alphaModFix amt="60000"`) {
		t.Fatalf("alphaModFix missing: %s", raw)
	}
	// 再次设置同一元素应替换而非重复。
	if err := pic.SetTransparency(25); err != nil {
		t.Fatalf("SetTransparency replace: %v", err)
	}
	raw, _ = PartBytes(p, PartName(s.PartName()))
	if strings.Count(string(raw), "alphaModFix") != 1 || !strings.Contains(string(raw), `amt="75000"`) {
		t.Fatalf("alphaModFix replace failed: %s", raw)
	}

	var buf bytes.Buffer
	if _, err := p.Write(t.Context(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	reopened, err := OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	defer reopened.Close()
	s2, err := reopened.Slide(0)
	if err != nil {
		t.Fatalf("Slide: %v", err)
	}
	shapes, err := s2.Shapes()
	if err != nil || len(shapes) != 1 {
		t.Fatalf("Shapes = %d, %v", len(shapes), err)
	}
	pic2, ok := shapes[0].(*PictureShape)
	if !ok {
		t.Fatalf("shape = %T", shapes[0])
	}
	got, err = pic2.Transparency()
	if err != nil || math.Abs(got-25) > 1e-9 {
		t.Fatalf("reopened Transparency = %v, %v", got, err)
	}
}

func TestPictureTransparency_RejectsInvalidWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	pic, err := s.AddPicture(context.Background(), BytesMedia(testPNG(10, 10, 70), "image/png"), PictureSpec{X: 0, Y: 0, Width: 1000000, Height: 1000000, Fit: FitStretch})
	if err != nil {
		t.Fatalf("AddPicture: %v", err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	for _, v := range []float64{-1, 101, math.NaN(), math.Inf(1)} {
		if err := pic.SetTransparency(v); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("SetTransparency(%v) err = %v", v, err)
		}
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("invalid transparency left residue")
	}
}
