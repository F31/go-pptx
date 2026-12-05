package pptx

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPreviewSaveReportsChangePlan(t *testing.T) {
	p := audioDeck(t)
	defer p.Close()
	s := SlidesOf(t, p)[0]
	if _, err := s.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Text: "preview"}); err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	rev := p.Revision()
	slideName := string(s.PartName())
	before, _ := PartBytes(p, PartName(slideName))

	preview, err := p.PreviewSave()
	if err != nil {
		t.Fatalf("PreviewSave: %v", err)
	}
	if preview.Revision != rev {
		t.Fatalf("Revision = %d, want %d", preview.Revision, rev)
	}
	if p.Revision() != rev {
		t.Fatal("PreviewSave changed revision")
	}
	after, _ := PartBytes(p, PartName(slideName))
	if string(before) != string(after) {
		t.Fatal("PreviewSave changed slide bytes")
	}
	if preview.Diagnostics != nil && len(preview.Diagnostics) != 0 {
		t.Fatalf("Diagnostics = %+v", preview.Diagnostics)
	}

	changed := false
	for _, name := range preview.ChangedParts {
		if name == slideName {
			changed = true
		}
	}
	if !changed {
		t.Fatalf("ChangedParts = %v, want %s", preview.ChangedParts, slideName)
	}
	var slidePart *SavePartPreview
	copied := false
	for i := range preview.Parts {
		part := &preview.Parts[i]
		switch part.Name {
		case slideName:
			slidePart = part
		case "/[Content_Types].xml":
			copied = part.Action == SavePartCopy
		}
	}
	if slidePart == nil || slidePart.Action != SavePartPatch || slidePart.NewBytes <= 0 {
		t.Fatalf("slide plan = %+v", slidePart)
	}
	if !copied {
		t.Fatal("unchanged Content_Types part should be copy")
	}
}

func TestPreviewSaveClosedAndEmpty(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	preview, err := p.PreviewSave()
	if err != nil {
		t.Fatalf("PreviewSave: %v", err)
	}
	if preview.Revision != p.Revision() || len(preview.ChangedParts) != 0 {
		t.Fatalf("empty preview = %+v", preview)
	}
	if len(preview.Parts) == 0 {
		t.Fatal("preview should list copy entries")
	}
	if err := p.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := p.PreviewSave(); !errors.Is(err, ErrClosed) {
		t.Fatalf("PreviewSave after Close = %v, want ErrClosed", err)
	}
}

func TestPreviewSaveDeletePlan(t *testing.T) {
	p := audioDeck(t)
	defer p.Close()
	s := SlidesOf(t, p)[0]
	name := string(s.PartName())
	if err := p.RemoveSlide(s.ID()); err != nil {
		t.Fatalf("RemoveSlide: %v", err)
	}
	preview, err := p.PreviewSave()
	if err != nil {
		t.Fatalf("PreviewSave: %v", err)
	}
	found := false
	for _, part := range preview.Parts {
		if part.Name == name {
			if part.Action != SavePartDelete {
				t.Fatalf("removed part action = %s, want delete", part.Action)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("removed part %s missing from preview", name)
	}
	if !strings.Contains(strings.Join(preview.ChangedParts, "\n"), name) {
		t.Fatalf("ChangedParts = %v, want %s", preview.ChangedParts, name)
	}
}

func TestPreviewSaveAutoModifiedPending(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	if err := p.SetCoreProperties(CorePropertiesPatch{Title: Optional[string]{Set: true, Value: "x"}}); err != nil {
		t.Fatalf("SetCoreProperties: %v", err)
	}
	preview, err := p.PreviewSave()
	if err != nil {
		t.Fatalf("PreviewSave: %v", err)
	}
	if !preview.AutoModifiedPending {
		t.Fatal("AutoModifiedPending = false, want true")
	}
	if err := p.SetCoreProperties(CorePropertiesPatch{Modified: Optional[time.Time]{Set: true, Value: time.Unix(1, 0).UTC()}}); err != nil {
		t.Fatalf("SetCoreProperties(Modified): %v", err)
	}
	preview, err = p.PreviewSave()
	if err != nil {
		t.Fatalf("PreviewSave(2): %v", err)
	}
	if preview.AutoModifiedPending {
		t.Fatal("AutoModifiedPending = true after explicit Modified")
	}
}
