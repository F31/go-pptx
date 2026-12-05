package pptx

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestBackground_SolidGradientAndInheritance(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	m, err := p.Master(0)
	if err != nil {
		t.Fatalf("Master: %v", err)
	}
	if err := m.SetBackground(context.Background(), BackgroundSpec{Fill: &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "EEEEEE"}}}); err != nil {
		t.Fatalf("master background: %v", err)
	}
	layout, err := p.Layouts()
	if err != nil {
		t.Fatalf("Layouts: %v", err)
	}
	if err := layout[2].SetBackground(context.Background(), BackgroundSpec{Fill: &FillSpec{
		Kind: FillGradient,
		Gradient: &GradientSpec{Stops: []GradientStopSpec{
			{Position: 0, Color: ColorSpec{RGB: "FFFFFF"}},
			{Position: 100000, Color: ColorSpec{RGB: "CCCCCC"}},
		}},
	}}); err != nil {
		t.Fatalf("layout background: %v", err)
	}
	s, err := p.AddSlideWithPlaceholders(layout[2])
	if err != nil {
		t.Fatalf("AddSlideWithPlaceholders: %v", err)
	}
	info, err := s.Background()
	if err != nil {
		t.Fatalf("slide Background: %v", err)
	}
	if info.Local || !info.FollowMaster {
		t.Fatalf("new slide background = %+v, want inherited", info)
	}
	if err := s.SetBackground(context.Background(), BackgroundSpec{Fill: &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "FF0000"}}}); err != nil {
		t.Fatalf("slide background: %v", err)
	}
	info, err = s.Background()
	if err != nil || !info.Local || info.Kind != "solid" {
		t.Fatalf("slide background = %+v, %v", info, err)
	}

	var buf bytes.Buffer
	if _, err := p.Write(context.Background(), &buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	path := filepath.Join(t.TempDir(), "bg.pptx")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write: %v", err)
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
	info, err = s2.Background()
	if err != nil || !info.Local || info.Kind != "solid" {
		t.Fatalf("reopen background = %+v, %v", info, err)
	}
	if err := s2.SetBackground(context.Background(), BackgroundSpec{FollowMaster: true}); err != nil {
		t.Fatalf("follow master: %v", err)
	}
	info, err = s2.Background()
	if err != nil || info.Local || !info.FollowMaster {
		t.Fatalf("after follow master = %+v, %v", info, err)
	}
}

func TestBackground_ImageDedupAndValidation(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	layouts, _ := p.Layouts()
	s, err := p.AddSlide(layouts[0])
	if err != nil {
		t.Fatalf("AddSlide: %v", err)
	}
	png := BytesMedia(testPNG(20, 10, 255), "image/png")
	if err := s.SetBackground(context.Background(), BackgroundSpec{Image: &BackgroundImage{Source: png}}); err != nil {
		t.Fatalf("SetBackground image: %v", err)
	}
	info, err := s.Background()
	if err != nil || info.Kind != "image" {
		t.Fatalf("background = %+v, %v", info, err)
	}
	// 同一图片再用于图片形状，应复用同一媒体 Part。
	if _, err := s.AddPicture(context.Background(), png, PictureSpec{X: 0, Y: 0, Width: 100000, Height: 50000, Fit: FitStretch}); err != nil {
		t.Fatalf("AddPicture: %v", err)
	}
	mediaCount := len(mediaParts(p))
	if mediaCount != 1 {
		t.Fatalf("media parts = %d, want 1 (dedup)", mediaCount)
	}
	if err := s.SetBackground(context.Background(), BackgroundSpec{}); err == nil {
		t.Fatal("empty background spec should fail")
	}
	if err := s.SetBackground(context.Background(), BackgroundSpec{
		FollowMaster: true,
		Fill:         &FillSpec{Kind: FillSolid, Color: ColorSpec{RGB: "FFFFFF"}},
	}); err == nil {
		t.Fatal("follow master + fill should fail")
	}
}

func TestBackground_ErrorBranches(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	if _, err := p.Master(9); err == nil {
		t.Fatal("master out of range should fail")
	}
	m, _ := p.Master(0)
	if m.PartName() == "" {
		t.Fatalf("master part empty")
	}
	_ = m.Name()
	if _, err := m.Background(); err != nil {
		t.Fatalf("master background: %v", err)
	}
	layouts, _ := p.Layouts()
	s, _ := p.AddSlide(layouts[0])
	if err := s.SetBackground(context.Background(), BackgroundSpec{}); err == nil {
		t.Fatal("empty spec should fail")
	}
	if err := s.SetBackground(context.Background(), BackgroundSpec{Image: &BackgroundImage{Source: BytesMedia([]byte("junk"), "")}}); err == nil {
		t.Fatal("invalid image should fail")
	}
	if err := s.SetBackground(context.Background(), BackgroundSpec{Image: &BackgroundImage{}}); err == nil {
		t.Fatal("nil image source should fail")
	}
	if _, err := layouts[0].Background(); err != nil {
		t.Fatalf("layout background read: %v", err)
	}
	var nilLayout *LayoutRef
	if err := nilLayout.SetBackground(context.Background(), BackgroundSpec{FollowMaster: true}); err == nil {
		t.Fatal("nil layout should fail")
	}
}
