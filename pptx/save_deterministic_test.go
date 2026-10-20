package pptx

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const detSource = "../testdata/corpus/s003-image/s003-image.pptx"

var detFixedTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func openDetSource(t *testing.T) *Presentation {
	t.Helper()
	p, err := Open(detSource)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = p.Close() })
	return p
}

func saveDetBytes(t *testing.T, p *Presentation, name string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	rep, err := p.Save(context.Background(), path,
		WithDeterministicSave(DeterministicSpec{FixedTime: detFixedTime}))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !rep.Deterministic {
		t.Fatal("SaveReport.Deterministic = false, want true")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	return b
}

func TestSaveDeterministic_StableBytesAndHeaders(t *testing.T) {
	var first []byte
	for i := 0; i < 3; i++ {
		p := openDetSource(t)
		if err := p.SetCoreProperties(CoreProperties{
			Title: NewOptional("deterministic-fixture"),
		}); err != nil {
			t.Fatalf("SetCoreProperties: %v", err)
		}
		b := saveDetBytes(t, p, fmt.Sprintf("out-%d.pptx", i))
		if i == 0 {
			first = b
			continue
		}
		if !bytes.Equal(first, b) {
			t.Fatalf("output %d differs from first save (sha %x vs %x)", i, sha256.Sum256(first), sha256.Sum256(b))
		}
	}

	src := openZipBytes(t, mustReadFile(t, detSource))
	out := openZipBytes(t, first)

	srcMedia := findZipFile(t, src, "ppt/media/image1.png")
	outMedia := findZipFile(t, out, "ppt/media/image1.png")
	if outMedia.Method != srcMedia.Method {
		t.Fatalf("raw media method = %d, want source method %d", outMedia.Method, srcMedia.Method)
	}
	if got := outMedia.ModTime().UTC(); !got.Equal(detFixedTime) {
		t.Fatalf("raw media ModTime = %s, want %s", got, detFixedTime)
	}
	// 该语料的媒体条目带 data descriptor，保存时走 Tier 1 重新封装；
	// CreateHeader 会写入 extended timestamp Extra，其值必须等于 FixedTime。
	// raw 直通路径的 header 规范化由 internal/opc 的白盒测试覆盖。
	for _, id := range zipExtraIDs(outMedia.Extra) {
		if !isTimestampExtraIDForTest(id) {
			continue
		}
		ts, ok := zipExtraTimestamp(outMedia.Extra, id)
		if !ok {
			t.Fatalf("timestamp Extra 0x%04x is malformed", id)
		}
		if ts != detFixedTime.Unix() {
			t.Fatalf("timestamp Extra 0x%04x = %d, want %d", id, ts, detFixedTime.Unix())
		}
	}

	core := readZipFile(t, out, "docProps/core.xml")
	if !strings.Contains(string(core), "2026-01-01T00:00:00Z") {
		t.Fatalf("core.xml does not contain fixed modified time:\n%s", core)
	}
}

func TestWriteDeterministic_MatchesSave(t *testing.T) {
	saveP := openDetSource(t)
	if err := saveP.SetCoreProperties(CoreProperties{Title: NewOptional("write-vs-save")}); err != nil {
		t.Fatalf("SetCoreProperties: %v", err)
	}
	saved := saveDetBytes(t, saveP, "saved.pptx")

	writeP := openDetSource(t)
	if err := writeP.SetCoreProperties(CoreProperties{Title: NewOptional("write-vs-save")}); err != nil {
		t.Fatalf("SetCoreProperties: %v", err)
	}
	var buf bytes.Buffer
	rep, err := writeP.Write(context.Background(), &buf,
		WithDeterministicSave(DeterministicSpec{FixedTime: detFixedTime}))
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !rep.Deterministic {
		t.Fatal("Write SaveReport.Deterministic = false, want true")
	}
	if !bytes.Equal(saved, buf.Bytes()) {
		t.Fatalf("Write bytes differ from Save (sha %x vs %x)", sha256.Sum256(saved), sha256.Sum256(buf.Bytes()))
	}
}

func TestSaveDeterministic_RejectsInvalidFixedTime(t *testing.T) {
	cases := []struct {
		name string
		spec DeterministicSpec
	}{
		{"zero", DeterministicSpec{}},
		{"before-1980", DeterministicSpec{FixedTime: time.Date(1979, 12, 31, 23, 59, 59, 0, time.UTC)}},
		{"after-2107", DeterministicSpec{FixedTime: time.Date(2108, 1, 1, 0, 0, 0, 0, time.UTC)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := openDetSource(t)
			out := filepath.Join(t.TempDir(), "out.pptx")
			_, err := p.Save(context.Background(), out, WithDeterministicSave(tc.spec))
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("Save error = %v, want ErrInvalidArgument", err)
			}
		})
	}
}

func TestGenerationDeterministic_Replay(t *testing.T) {
	const runs = 8
	var first [32]byte
	for i := 0; i < runs; i++ {
		p := openDetSource(t)
		s, err := p.Slide(0)
		if err != nil {
			t.Fatalf("Slide(0): %v", err)
		}
		if _, err := s.AddTextBox(TextBoxSpec{
			X: 100000, Y: 200000, Width: 3000000, Height: 400000,
			Text: "deterministic replay",
		}); err != nil {
			t.Fatalf("AddTextBox: %v", err)
		}
		if _, err := s.AddTable(context.Background(), TableSpec{
			X: 100000, Y: 800000, Width: 3000000, Height: 1000000,
			Rows: [][]string{{"a", "b"}, {"c", "d"}},
		}); err != nil {
			t.Fatalf("AddTable: %v", err)
		}
		out := filepath.Join(t.TempDir(), fmt.Sprintf("gen-%d.pptx", i))
		if _, err := p.Save(context.Background(), out,
			WithDeterministicSave(DeterministicSpec{FixedTime: detFixedTime})); err != nil {
			t.Fatalf("Save: %v", err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatalf("read output: %v", err)
		}
		sum := sha256.Sum256(b)
		if i == 0 {
			first = sum
			continue
		}
		if sum != first {
			t.Fatalf("generation run %d sha = %x, want %x", i, sum, first)
		}
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

func openZipBytes(t *testing.T, b []byte) *zip.Reader {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	return zr
}

func findZipFile(t *testing.T, zr *zip.Reader, name string) *zip.File {
	t.Helper()
	for _, f := range zr.File {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("zip entry %q not found", name)
	return nil
}

func readZipFile(t *testing.T, zr *zip.Reader, name string) []byte {
	t.Helper()
	f := findZipFile(t, zr, name)
	rc, err := f.Open()
	if err != nil {
		t.Fatalf("open %s: %v", name, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return b
}

func zipExtraIDs(extra []byte) []uint16 {
	var ids []uint16
	for len(extra) >= 4 {
		id := binary.LittleEndian.Uint16(extra[0:2])
		n := int(binary.LittleEndian.Uint16(extra[2:4]))
		if n > len(extra)-4 {
			break
		}
		ids = append(ids, id)
		extra = extra[4+n:]
	}
	return ids
}

func isTimestampExtraIDForTest(id uint16) bool {
	switch id {
	case 0x5455, 0x000a, 0x5855, 0x7855:
		return true
	}
	return false
}

// zipExtraTimestamp 读取 0x5455 extended timestamp 的 mtime。
func zipExtraTimestamp(extra []byte, want uint16) (int64, bool) {
	for len(extra) >= 4 {
		id := binary.LittleEndian.Uint16(extra[0:2])
		n := int(binary.LittleEndian.Uint16(extra[2:4]))
		if n > len(extra)-4 {
			return 0, false
		}
		data := extra[4 : 4+n]
		if id == want && id == 0x5455 && len(data) >= 5 {
			if data[0]&1 == 0 {
				return 0, false
			}
			return int64(binary.LittleEndian.Uint32(data[1:5])), true
		}
		extra = extra[4+n:]
	}
	return 0, false
}
