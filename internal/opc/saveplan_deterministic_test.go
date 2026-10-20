package opc

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"testing"
	"time"
)

func TestDeterministicRawHeader(t *testing.T) {
	media := rawHdrEntry{
		name:    "ppt/media/image1.bin",
		content: []byte("raw-payload"),
		method:  zip.Store,
	}
	pk := rawGuardPackage(t, media)
	plan, err := BuildSavePlan(pk, &ChangeSet{})
	if err != nil {
		t.Fatalf("BuildSavePlan: %v", err)
	}
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	if err := plan.Write(pk, &buf, WithWriteDeterministic(&Deterministic{FixedTime: fixed})); err != nil {
		t.Fatalf("Write: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	var got *zip.File
	for _, f := range zr.File {
		if f.Name == "ppt/media/image1.bin" {
			got = f
		}
	}
	if got == nil {
		t.Fatal("media entry missing")
	}
	if got.Method != zip.Store {
		t.Fatalf("raw media method = %d, want Store (source frame must be preserved)", got.Method)
	}
	if mt := got.ModTime().UTC(); !mt.Equal(fixed) {
		t.Fatalf("raw media ModTime = %s, want %s", mt, fixed)
	}
	for len(got.Extra) >= 4 {
		id := binary.LittleEndian.Uint16(got.Extra[0:2])
		n := int(binary.LittleEndian.Uint16(got.Extra[2:4]))
		if n > len(got.Extra)-4 {
			break
		}
		if isTimestampExtraID(id) {
			t.Fatalf("raw media Extra still contains timestamp field 0x%04x", id)
		}
		got.Extra = got.Extra[4+n:]
	}
}

func TestStripTimestampExtra(t *testing.T) {
	ext := func(id uint16, data []byte) []byte {
		b := make([]byte, 4+len(data))
		binary.LittleEndian.PutUint16(b[0:2], id)
		binary.LittleEndian.PutUint16(b[2:4], uint16(len(data)))
		copy(b[4:], data)
		return b
	}
	in := append(ext(0x5455, []byte{1, 0, 0, 0, 0}), ext(0x0001, []byte("zip64"))...)
	out := stripTimestampExtra(in)
	want := ext(0x0001, []byte("zip64"))
	if !bytes.Equal(out, want) {
		t.Fatalf("stripTimestampExtra = %x, want %x", out, want)
	}
	if got := stripTimestampExtra(nil); got != nil {
		t.Fatalf("stripTimestampExtra(nil) = %x, want nil", got)
	}
}

func TestSavePlanDiagnosticsSorted(t *testing.T) {
	data := zipBytes(t, map[string]string{
		"[Content_Types].xml": miniContentTypes(""),
		"_rels/.rels":         miniRels(rel("rId1", RelOfficeDocument, "ppt/deck.xml")),
		"ppt/deck.xml":        `<p:presentation xmlns:p="urn:p"/>`,
		"ppt/_rels/deck.xml.rels": miniRels(
			rel("rId1", RelSlide, "slides/slide1.xml") +
				rel("rId2", RelSlide, "slides/slide2.xml")),
		"ppt/slides/slide1.xml": `<p:sld xmlns:p="urn:p"/>`,
		"ppt/slides/slide2.xml": `<p:sld xmlns:p="urn:p"/>`,
	})
	pk, err := Load(bytes.NewReader(data), int64(len(data)), Budget{})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	plan, err := BuildSavePlan(pk, &ChangeSet{Deleted: map[PartName]bool{
		"/ppt/slides/slide1.xml": true,
		"/ppt/slides/slide2.xml": true,
	}})
	if err != nil {
		t.Fatalf("BuildSavePlan: %v", err)
	}
	if len(plan.Diagnostics) != 2 {
		t.Fatalf("diagnostics = %d, want 2: %v", len(plan.Diagnostics), plan.Diagnostics)
	}
	for i := 1; i < len(plan.Diagnostics); i++ {
		a, b := plan.Diagnostics[i-1], plan.Diagnostics[i]
		if a.Part > b.Part || (a.Part == b.Part && a.Code > b.Code) ||
			(a.Part == b.Part && a.Code == b.Code && a.Message > b.Message) {
			t.Fatalf("diagnostics not sorted at %d: %+v then %+v", i, a, b)
		}
	}
}

func TestDeterministicValidate(t *testing.T) {
	cases := []struct {
		name string
		det  *Deterministic
		ok   bool
	}{
		{"nil", nil, true},
		{"valid", &Deterministic{FixedTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, true},
		{"zero", &Deterministic{}, false},
		{"before", &Deterministic{FixedTime: time.Date(1979, 12, 31, 0, 0, 0, 0, time.UTC)}, false},
		{"after", &Deterministic{FixedTime: time.Date(2108, 1, 1, 0, 0, 0, 0, time.UTC)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.det.validate()
			if tc.ok && err != nil {
				t.Fatalf("validate = %v, want nil", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("validate = nil, want error")
			}
		})
	}
}

func TestWriteRejectsInvalidDeterministic(t *testing.T) {
	pk := rawGuardPackage(t, rawHdrEntry{name: "ppt/media/a.bin", content: []byte("x"), method: zip.Store})
	plan, err := BuildSavePlan(pk, &ChangeSet{})
	if err != nil {
		t.Fatalf("BuildSavePlan: %v", err)
	}
	var buf bytes.Buffer
	if err := plan.Write(pk, &buf, WithWriteDeterministic(&Deterministic{})); err == nil {
		t.Fatal("Write accepted zero FixedTime")
	}
}

func TestSaveToFileDeterministic(t *testing.T) {
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	pk := rawGuardPackage(t, rawHdrEntry{name: "ppt/media/a.bin", content: []byte("x"), method: zip.Store})
	plan, err := BuildSavePlan(pk, &ChangeSet{})
	if err != nil {
		t.Fatalf("BuildSavePlan: %v", err)
	}
	out := t.TempDir() + "/det.pptx"
	if err := plan.SaveToFile(pk, out, WithDeterministic(&Deterministic{FixedTime: fixed})); err != nil {
		t.Fatalf("SaveToFile: %v", err)
	}
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatalf("zip.OpenReader: %v", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "ppt/media/a.bin" {
			continue
		}
		if mt := f.ModTime().UTC(); !mt.Equal(fixed) {
			t.Fatalf("media ModTime = %s, want %s", mt, fixed)
		}
		return
	}
	t.Fatal("media entry missing")
}

func TestStripTimestampExtraMalformed(t *testing.T) {
	trailing := []byte{0x55, 0x54}
	if got := stripTimestampExtra(trailing); !bytes.Equal(got, trailing) {
		t.Fatalf("trailing = %x, want %x", got, trailing)
	}
	bad := []byte{0x55, 0x54, 0x0a, 0x00, 0x01}
	if got := stripTimestampExtra(bad); !bytes.Equal(got, bad) {
		t.Fatalf("malformed = %x, want %x", got, bad)
	}
	onlyTS := []byte{0x55, 0x54, 0x01, 0x00, 0x00}
	if got := stripTimestampExtra(onlyTS); got != nil {
		t.Fatalf("only timestamp = %x, want nil", got)
	}
}
