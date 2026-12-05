package pptx

import (
	"errors"
	"testing"
)

func TestPartBytesErr(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	b, err := PartBytesErr(p, "/ppt/presentation.xml")
	if err != nil || len(b) == 0 {
		t.Fatalf("presentation bytes = %d, %v", len(b), err)
	}
	if _, err := PartBytesErr(p, "/missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v", err)
	}
	if _, err := PartBytesErr(p, "bad"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bad name err = %v", err)
	}
	if _, err := PartBytesErr(nil, "/x"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("nil presentation err = %v", err)
	}
	if err := p.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := PartBytesErr(p, "/ppt/presentation.xml"); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed err = %v", err)
	}
}
