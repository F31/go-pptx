package pptx

import (
	"context"
	"errors"
	"math"
	"testing"
)

func TestPtRectEMU(t *testing.T) {
	cases := []struct {
		name string
		in   PtRect
		want Rect
	}{
		{"whole-points", PtRect{0, 0, 10, 20}, Rect{X: 0, Y: 0, W: 127000, H: 254000}},
		{"negative", PtRect{-1, -2, 0, 0}, Rect{X: -12700, Y: -25400, W: 12700, H: 25400}},
		{"round-half-even", PtRect{1.5 / 12700, 2.5 / 12700, 3.5 / 12700, 5.5 / 12700},
			Rect{X: 2, Y: 2, W: 2, H: 4}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.EMU()
			if err != nil {
				t.Fatalf("EMU: %v", err)
			}
			if got != tc.want {
				t.Fatalf("EMU = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestPtRectEMUErrors(t *testing.T) {
	cases := []struct {
		name string
		in   PtRect
		want error
	}{
		{"reversed-x", PtRect{X0: 1, Y0: 0, X1: 0, Y1: 1}, ErrInvalidArgument},
		{"reversed-y", PtRect{X0: 0, Y0: 1, X1: 1, Y1: 0}, ErrInvalidArgument},
		{"nan", PtRect{X0: math.NaN(), X1: 1}, ErrInvalidArgument},
		{"inf", PtRect{X1: math.Inf(1)}, ErrInvalidArgument},
		{"overflow", PtRect{X0: 0, Y0: 0, X1: 1e300, Y1: 1}, ErrLimitExceeded},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.in.EMU()
			if !errors.Is(err, tc.want) {
				t.Fatalf("EMU error = %v, want %v", err, tc.want)
			}
		})
	}
}

func ptTestSlide(t *testing.T) *Slide {
	t.Helper()
	p := openDetSource(t)
	s, err := p.Slide(0)
	if err != nil {
		t.Fatalf("Slide(0): %v", err)
	}
	return s
}

func TestAddTextBoxPtMatchesEMU(t *testing.T) {
	emu := Rect{X: 127000, Y: 254000, W: 381000, H: 508000}
	a, err := ptTestSlide(t).AddTextBox(TextBoxSpec{
		X: int64(emu.X), Y: int64(emu.Y), Width: int64(emu.W), Height: int64(emu.H),
		Text: "same",
	})
	if err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	b, err := ptTestSlide(t).AddTextBoxPt(TextBoxSpecPt{
		Rect: PtRect{10, 20, 40, 60},
		Text: "same",
	})
	if err != nil {
		t.Fatalf("AddTextBoxPt: %v", err)
	}
	gotA, err := a.Bounds()
	if err != nil {
		t.Fatalf("Bounds(emu): %v", err)
	}
	gotB, err := b.Bounds()
	if err != nil {
		t.Fatalf("Bounds(pt): %v", err)
	}
	if gotA != emu || gotB != emu {
		t.Fatalf("bounds emu=%+v pt=%+v, want %+v", gotA, gotB, emu)
	}
}

func TestAddAutoShapePtMatchesEMU(t *testing.T) {
	emu := Rect{X: 0, Y: 0, W: 127000, H: 127000}
	a, err := ptTestSlide(t).AddAutoShape(AutoShapeSpec{
		X: 0, Y: 0, Width: int64(emu.W), Height: int64(emu.H), Geometry: "rect",
	})
	if err != nil {
		t.Fatalf("AddAutoShape: %v", err)
	}
	b, err := ptTestSlide(t).AddAutoShapePt(AutoShapeSpecPt{
		Rect: PtRect{0, 0, 10, 10}, Geometry: "rect",
	})
	if err != nil {
		t.Fatalf("AddAutoShapePt: %v", err)
	}
	gotA, err := a.Bounds()
	if err != nil {
		t.Fatalf("Bounds(emu): %v", err)
	}
	gotB, err := b.Bounds()
	if err != nil {
		t.Fatalf("Bounds(pt): %v", err)
	}
	if gotA != emu || gotB != emu {
		t.Fatalf("bounds emu=%+v pt=%+v, want %+v", gotA, gotB, emu)
	}
}

func TestAddPicturePtMatchesEMU(t *testing.T) {
	src := BytesMedia(testPNG(10, 10, 200), "image/png")
	a, err := ptTestSlide(t).AddPicture(context.Background(), src, PictureSpec{
		X: 0, Y: 0, Width: 1270000, Height: 635000, Fit: FitStretch,
	})
	if err != nil {
		t.Fatalf("AddPicture: %v", err)
	}
	b, err := ptTestSlide(t).AddPicturePt(context.Background(), src, PictureSpecPt{
		Rect: PtRect{0, 0, 100, 50}, Fit: FitStretch,
	})
	if err != nil {
		t.Fatalf("AddPicturePt: %v", err)
	}
	want := Rect{X: 0, Y: 0, W: 1270000, H: 635000}
	gotA, err := a.Bounds()
	if err != nil {
		t.Fatalf("Bounds(emu): %v", err)
	}
	gotB, err := b.Bounds()
	if err != nil {
		t.Fatalf("Bounds(pt): %v", err)
	}
	if gotA != want || gotB != want {
		t.Fatalf("bounds emu=%+v pt=%+v, want %+v", gotA, gotB, want)
	}
}

func TestAddPicturePtOriginalSizeUsesTopLeft(t *testing.T) {
	ps, err := ptTestSlide(t).AddPicturePt(context.Background(),
		BytesMedia(testPNG(10, 10, 200), "image/png"),
		PictureSpecPt{Rect: PtRect{X0: 10, Y0: 20}})
	if err != nil {
		t.Fatalf("AddPicturePt: %v", err)
	}
	got, err := ps.Bounds()
	if err != nil {
		t.Fatalf("Bounds: %v", err)
	}
	if got.X != 127000 || got.Y != 254000 {
		t.Fatalf("position = (%d,%d), want (127000,254000)", got.X, got.Y)
	}
}
