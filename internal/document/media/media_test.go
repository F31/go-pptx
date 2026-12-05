package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/F31/go-pptx/v2/internal/errs"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 3))); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return buf.Bytes()
}

func jpegBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 5)), nil); err != nil {
		t.Fatalf("jpeg encode: %v", err)
	}
	return buf.Bytes()
}

func TestFileMedia(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.bin")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := FileMedia(path)
	if m.DeclaredType() != "" {
		t.Errorf("DeclaredType = %q", m.DeclaredType())
	}
	rc, err := m.Open(context.Background())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	got, _ := io.ReadAll(rc)
	if string(got) != "hello" {
		t.Errorf("data = %q", got)
	}
	// 不存在的路径：构造不算错，Open 才报错。
	if _, err := FileMedia(filepath.Join(dir, "missing")).Open(context.Background()); err == nil {
		t.Error("missing file should error on Open")
	}
	// ctx 取消。
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Open(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled Open err = %v", err)
	}
}

func TestBytesMediaAndFuncMedia(t *testing.T) {
	data := []byte("abc")
	m := BytesMedia(data, "  image/png ")
	data[0] = 'z' // 构造后改写不影响
	rc, err := m.Open(context.Background())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, _ := io.ReadAll(rc)
	rc.Close()
	if string(got) != "abc" {
		t.Errorf("copy semantics broken: %q", got)
	}
	if m.DeclaredType() != "image/png" {
		t.Errorf("DeclaredType = %q", m.DeclaredType())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Open(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled bytes Open err = %v", err)
	}

	fm := FuncMedia(func(context.Context) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("fn")), nil
	}, "text/plain")
	if fm.DeclaredType() != "text/plain" {
		t.Errorf("func DeclaredType = %q", fm.DeclaredType())
	}
	rc2, err := fm.Open(context.Background())
	if err != nil {
		t.Fatalf("func Open: %v", err)
	}
	b, _ := io.ReadAll(rc2)
	rc2.Close()
	if string(b) != "fn" {
		t.Errorf("func data = %q", b)
	}
}

func TestReaderMedia(t *testing.T) {
	if _, err := ReaderMedia(nil, ""); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Errorf("nil reader err = %v", err)
	}
	m, err := ReaderMedia(strings.NewReader("data"), "")
	if err != nil {
		t.Fatalf("ReaderMedia: %v", err)
	}
	got, err := ReadMedia(context.Background(), m)
	if err != nil || string(got) != "data" {
		t.Fatalf("ReadMedia = %q, %v", got, err)
	}
}

func TestReadMediaErrors(t *testing.T) {
	if _, err := ReadMedia(context.Background(), nil); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Errorf("nil src err = %v", err)
	}
	// Open 返回错误。
	if _, err := ReadMedia(context.Background(), &funcMedia{open: func(context.Context) (io.ReadCloser, error) {
		return nil, errors.New("boom")
	}}); err == nil {
		t.Error("Open error should propagate")
	}
	// Open 返回 nil 流。
	if _, err := ReadMedia(context.Background(), &funcMedia{open: func(context.Context) (io.ReadCloser, error) {
		return nil, nil
	}}); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Errorf("nil stream err = %v", err)
	}
	// ctx 为 nil 时回退 Background。
	m, _ := ReaderMedia(strings.NewReader("x"), "")
	if _, err := ReadMedia(nil, m); err != nil {
		t.Errorf("nil ctx: %v", err)
	}
}

func TestReadBounded(t *testing.T) {
	got, err := ReadBounded(context.Background(), strings.NewReader("hello"), 100)
	if err != nil || string(got) != "hello" {
		t.Fatalf("ReadBounded = %q, %v", got, err)
	}
	if _, err := ReadBounded(context.Background(), strings.NewReader(strings.Repeat("x", 20)), 10); !errors.Is(err, errs.ErrLimitExceeded) {
		t.Errorf("limit err = %v", err)
	}
	// 读取错误传播。
	if _, err := ReadBounded(context.Background(), errReader{}, 100); err == nil {
		t.Error("read error should propagate")
	}
	// ctx 取消。
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadBounded(ctx, strings.NewReader("x"), 100); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled err = %v", err)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read boom") }

func TestSniffAndProbeImage(t *testing.T) {
	// PNG。
	k, err := SniffImage(pngBytes(t))
	if err != nil || k.CT != CTImagePNG || k.Ext != "png" || k.Width != 2 || k.Hgt != 3 || k.ByteSize == 0 {
		t.Fatalf("png kind = %+v err=%v", k, err)
	}
	// JPEG。
	jk, err := SniffImage(jpegBytes(t))
	if err != nil || jk.CT != CTImageJPEG || jk.Ext != "jpg" || jk.Width != 4 || jk.Hgt != 5 {
		t.Fatalf("jpeg kind = %+v err=%v", jk, err)
	}
	// 损坏 PNG 魔数。
	if _, err := SniffImage(append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, 0x00, 0x01)); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Errorf("corrupt png err = %v", err)
	}
	// 损坏 JPEG 魔数。
	if _, err := SniffImage([]byte{0xff, 0xd8, 0xff, 0x00}); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Errorf("corrupt jpeg err = %v", err)
	}
	// 截断 GIF 魔数：结构损坏 → ErrInvalidArgument。
	if _, err := SniffImage([]byte("GIF89a...")); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Errorf("gif truncated err = %v", err)
	}
	// 不支持的格式。
	if _, err := SniffImage([]byte("not an image")); !errors.Is(err, errs.ErrUnsupportedFormat) {
		t.Errorf("unsupported err = %v", err)
	}
	// ProbeImage：声明不匹配。
	if _, err := ProbeImage(pngBytes(t), "image/jpeg"); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Errorf("mismatch err = %v", err)
	}
	// 声明匹配（含 jpg↔jpeg 等价）。
	if _, err := ProbeImage(jpegBytes(t), "image/jpg"); err != nil {
		t.Errorf("jpg alias should match: %v", err)
	}
	// 空声明。
	if _, err := ProbeImage(pngBytes(t), ""); err != nil {
		t.Errorf("empty declared: %v", err)
	}
}

func TestImageTypeEqual(t *testing.T) {
	if !ImageTypeEqual("IMAGE/JPG", "image/jpeg") {
		t.Error("jpg/jpeg alias should be equal")
	}
	if ImageTypeEqual("image/png", "image/jpeg") {
		t.Error("png/jpeg should differ")
	}
	if !ImageTypeEqual(" image/png ", "image/png") {
		t.Error("trim should apply")
	}
}

func TestSniffImage_ExtendedFormats(t *testing.T) {
	// GIF
	var gifBuf bytes.Buffer
	pal := image.NewPaletted(image.Rect(0, 0, 3, 4), []color.Color{color.Black, color.White})
	if err := gif.Encode(&gifBuf, pal, nil); err != nil {
		t.Fatalf("gif encode: %v", err)
	}
	k, err := SniffImage(gifBuf.Bytes())
	if err != nil || k.CT != "image/gif" || k.Ext != "gif" || k.Width != 3 || k.Hgt != 4 {
		t.Fatalf("gif kind = %+v err=%v", k, err)
	}
	// BMP
	bmp := make([]byte, 26)
	copy(bmp, "BM")
	binary.LittleEndian.PutUint32(bmp[18:22], 10)
	binary.LittleEndian.PutUint32(bmp[22:26], 20)
	kb, err := SniffImage(bmp)
	if err != nil || kb.CT != "image/bmp" || kb.Width != 10 || kb.Hgt != 20 {
		t.Fatalf("bmp kind = %+v err=%v", kb, err)
	}
	// TIFF
	ti := make([]byte, 38)
	copy(ti, []byte{'I', 'I', 42, 0})
	binary.LittleEndian.PutUint32(ti[4:8], 8)
	binary.LittleEndian.PutUint16(ti[8:10], 2)
	binary.LittleEndian.PutUint16(ti[10:12], 256)
	binary.LittleEndian.PutUint16(ti[12:14], 4)
	binary.LittleEndian.PutUint32(ti[14:18], 1)
	binary.LittleEndian.PutUint32(ti[18:22], 11)
	binary.LittleEndian.PutUint16(ti[22:24], 257)
	binary.LittleEndian.PutUint16(ti[24:26], 4)
	binary.LittleEndian.PutUint32(ti[26:30], 1)
	binary.LittleEndian.PutUint32(ti[30:34], 12)
	kt, err := SniffImage(ti)
	if err != nil || kt.CT != "image/tiff" || kt.Width != 11 || kt.Hgt != 12 {
		t.Fatalf("tiff kind = %+v err=%v", kt, err)
	}
	// EMF
	emf := make([]byte, 44)
	binary.LittleEndian.PutUint32(emf[0:4], 1)
	copy(emf[40:44], " EMF")
	binary.LittleEndian.PutUint32(emf[8:12], 0)
	binary.LittleEndian.PutUint32(emf[12:16], 0)
	binary.LittleEndian.PutUint32(emf[16:20], 21)
	binary.LittleEndian.PutUint32(emf[20:24], 22)
	ke, err := SniffImage(emf)
	if err != nil || ke.CT != "image/emf" || ke.Width != 21 || ke.Hgt != 22 {
		t.Fatalf("emf kind = %+v err=%v", ke, err)
	}
	// WMF placeable header
	wmf := make([]byte, 18)
	binary.LittleEndian.PutUint32(wmf[0:4], 0x9AC6CDD7)
	binary.LittleEndian.PutUint16(wmf[6:8], 0)
	binary.LittleEndian.PutUint16(wmf[8:10], 0)
	binary.LittleEndian.PutUint16(wmf[10:12], 31)
	binary.LittleEndian.PutUint16(wmf[12:14], 32)
	kw, err := SniffImage(wmf)
	if err != nil || kw.CT != "image/wmf" || kw.Width != 31 || kw.Hgt != 32 {
		t.Fatalf("wmf kind = %+v err=%v", kw, err)
	}
}

func TestSniffImage_InvalidExtendedHeaders(t *testing.T) {
	if _, err := SniffImage([]byte("BM")); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("truncated bmp err = %v", err)
	}
	if _, err := SniffImage([]byte{'I', 'I', 42, 0, 8, 0, 0, 0}); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("empty tiff err = %v", err)
	}
	if _, err := SniffImage([]byte{1, 0, 0, 0}); !errors.Is(err, errs.ErrUnsupportedFormat) {
		t.Fatalf("junk err = %v", err)
	}
}

func TestSniffImage_CoverageBranches(t *testing.T) {
	// BMP zero width
	bmp := make([]byte, 26)
	copy(bmp, "BM")
	binary.LittleEndian.PutUint16(bmp[18:20], 0)
	binary.LittleEndian.PutUint16(bmp[22:24], 1)
	if _, err := SniffImage(bmp); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("bmp zero err = %v", err)
	}
	// TIFF bad IFD offset
	ti := make([]byte, 8)
	copy(ti, []byte{'I', 'I', 42, 0})
	binary.LittleEndian.PutUint32(ti[4:8], 1000)
	if _, err := SniffImage(ti); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("tiff offset err = %v", err)
	}
	// TIFF truncated IFD
	ti2 := make([]byte, 10)
	copy(ti2, []byte{'I', 'I', 42, 0})
	binary.LittleEndian.PutUint32(ti2[4:8], 8)
	binary.LittleEndian.PutUint16(ti2[8:10], 1)
	if _, err := SniffImage(ti2); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("tiff truncated err = %v", err)
	}
	// TIFF big-endian
	tbe := make([]byte, 38)
	copy(tbe, []byte{'M', 'M', 0, 42})
	binary.BigEndian.PutUint32(tbe[4:8], 8)
	binary.BigEndian.PutUint16(tbe[8:10], 2)
	binary.BigEndian.PutUint16(tbe[10:12], 256)
	binary.BigEndian.PutUint16(tbe[12:14], 4)
	binary.BigEndian.PutUint32(tbe[14:18], 1)
	binary.BigEndian.PutUint32(tbe[18:22], 7)
	binary.BigEndian.PutUint16(tbe[22:24], 257)
	binary.BigEndian.PutUint16(tbe[24:26], 4)
	binary.BigEndian.PutUint32(tbe[26:30], 1)
	binary.BigEndian.PutUint32(tbe[30:34], 8)
	if k, err := SniffImage(tbe); err != nil || k.Width != 7 || k.Hgt != 8 {
		t.Fatalf("big-endian tiff = %+v %v", k, err)
	}
	// EMF zero bounds
	emf := make([]byte, 44)
	binary.LittleEndian.PutUint32(emf[0:4], 1)
	copy(emf[40:44], " EMF")
	if _, err := SniffImage(emf); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("emf zero err = %v", err)
	}
	// WMF zero bounds
	wmf := make([]byte, 18)
	binary.LittleEndian.PutUint32(wmf[0:4], 0x9AC6CDD7)
	if _, err := SniffImage(wmf); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("wmf zero err = %v", err)
	}
	// MIME aliases
	for a, b := range map[string]string{"image/jpg": "image/jpeg", "image/x-ms-bmp": "image/bmp", "image/x-emf": "image/emf", "image/x-wmf": "image/wmf"} {
		if !ImageTypeEqual(a, b) {
			t.Errorf("alias %s != %s", a, b)
		}
	}
}
