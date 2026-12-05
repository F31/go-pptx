package pptx

import "testing"

func TestReadCacheReusesRelsAndStyleEnv(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()

	rels1, ok1, err := p.relsOf(p.main)
	if err != nil || !ok1 || len(rels1) == 0 {
		t.Fatalf("relsOf = %v, %v, %v", rels1, ok1, err)
	}
	rels2, ok2, err := p.relsOf(p.main)
	if err != nil || !ok2 || len(rels2) == 0 {
		t.Fatalf("relsOf(2) = %v, %v, %v", rels2, ok2, err)
	}
	if &rels1[0] != &rels2[0] {
		t.Fatal("relsOf was not served from cache")
	}

	env1, err := p.styleEnv(s.part)
	if err != nil {
		t.Fatalf("styleEnv: %v", err)
	}
	env2, err := p.styleEnv(s.part)
	if err != nil {
		t.Fatalf("styleEnv(2): %v", err)
	}
	if env1 != env2 {
		t.Fatal("styleEnv was not served from cache")
	}
}

func TestReadCacheInvalidatedOnCommit(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	rels1, _, err := p.relsOf(p.main)
	if err != nil || len(rels1) == 0 {
		t.Fatalf("relsOf: %v, %v", rels1, err)
	}
	env1, err := p.styleEnv(s.part)
	if err != nil {
		t.Fatalf("styleEnv: %v", err)
	}

	if _, err := s.AddTextBox(TextBoxSpec{X: 0, Y: 0, Width: 1000000, Height: 500000, Text: "x"}); err != nil {
		t.Fatalf("AddTextBox: %v", err)
	}
	rels2, _, err := p.relsOf(p.main)
	if err != nil || len(rels2) == 0 {
		t.Fatalf("relsOf after commit: %v, %v", rels2, err)
	}
	if &rels1[0] == &rels2[0] {
		t.Fatal("rels cache survived commit")
	}
	env2, err := p.styleEnv(s.part)
	if err != nil {
		t.Fatalf("styleEnv after commit: %v", err)
	}
	if env1 == env2 {
		t.Fatal("style env cache survived commit")
	}
}
