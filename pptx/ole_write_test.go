package pptx

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/F31/go-pptx/v2/internal/opc"
)

func TestAddOLEObject_Package(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	obj, err := s.AddOLEObject(context.Background(), OLEObjectSpec{
		Data: []byte("ole-binary"), ProgID: "Package", Name: "Obj",
		X: 100000, Y: 200000, Width: 2000000, Height: 1000000, AltText: "embedded",
	})
	if err != nil {
		t.Fatalf("AddOLEObject: %v", err)
	}
	if obj.Kind() != ShapeGraphicFrame {
		t.Fatalf("kind = %v", obj.Kind())
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `<p:oleObj`) || !strings.Contains(string(raw), `progId="Package"`) || !strings.Contains(string(raw), `<p:pic>`) {
		t.Fatalf("OLE XML missing: %s", raw)
	}
	if _, err := p.partBytes("/ppt/embeddings/oleObject1.bin"); err != nil {
		t.Fatalf("OLE part missing: %v", err)
	}
	rels, _, err := p.relsOf(s.part)
	if err != nil {
		t.Fatalf("rels: %v", err)
	}
	var oleID, imgID string
	for _, r := range rels {
		if r.Type == relOLEObject {
			oleID = r.ID
		}
		if r.Type == relImage {
			imgID = r.ID
		}
	}
	if oleID == "" || imgID == "" || oleID == imgID {
		t.Fatalf("OLE/image rels = %q/%q", oleID, imgID)
	}
}

func TestAddOLEObject_RejectsInvalidWithoutResidue(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	if _, err := s.AddOLEObject(context.Background(), OLEObjectSpec{ProgID: "Package", Width: 1, Height: 1}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("empty data err = %v", err)
	}
	if _, err := s.AddOLEObject(context.Background(), OLEObjectSpec{Data: []byte("x"), ProgID: "bad id", Width: 1, Height: 1}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bad progid err = %v", err)
	}
	if _, err := s.AddOLEObject(context.Background(), OLEObjectSpec{Data: []byte("x"), ProgID: "Package", Width: 0, Height: 1}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("zero size err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatalf("invalid OLE left residue")
	}
}

func TestAddOLEObject_Linked(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	if _, err := s.AddOLEObject(context.Background(), OLEObjectSpec{
		LinkTarget: `C:\data\book.xls`, ProgID: "Excel.Sheet.8", Name: "Linked",
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
	}); err != nil {
		t.Fatalf("AddOLEObject linked: %v", err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `<p:link updateAutomatic="1"/>`) || strings.Contains(string(raw), `<p:embed/>`) {
		t.Fatalf("linked OLE XML = %s", raw)
	}
	rels, _, err := p.relsOf(s.part)
	if err != nil {
		t.Fatalf("rels: %v", err)
	}
	linked := false
	for _, r := range rels {
		if r.Type == relOLEObject && r.Mode == opc.TargetExternal && r.Target == `C:\data\book.xls` {
			linked = true
		}
	}
	if !linked {
		t.Fatalf("external OLE rel missing")
	}
	if _, err := p.partBytes("/ppt/embeddings/oleObject1.xls"); err == nil {
		t.Fatal("linked OLE should not add embedding part")
	}
}

func TestAddOLEObject_ShowAsIconAndManualLink(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	if _, err := s.AddOLEObject(context.Background(), OLEObjectSpec{
		Data: []byte("ole-binary"), ProgID: "Package", Name: "Icon",
		X: 0, Y: 0, Width: 1000000, Height: 1000000, ShowAsIcon: true,
	}); err != nil {
		t.Fatalf("ShowAsIcon: %v", err)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `showAsIcon="1"`) {
		t.Fatalf("showAsIcon missing: %s", raw)
	}
	if _, err := s.AddOLEObject(context.Background(), OLEObjectSpec{
		LinkTarget: `C:\data\book.xls`, ProgID: "Excel.Sheet.8", Name: "Manual",
		X: 0, Y: 0, Width: 1000000, Height: 1000000, LinkManualUpdate: true,
	}); err != nil {
		t.Fatalf("manual link: %v", err)
	}
	raw, _ = PartBytes(p, PartName(s.PartName()))
	if !strings.Contains(string(raw), `<p:link updateAutomatic="0"/>`) {
		t.Fatalf("manual link missing: %s", raw)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	if _, err := s.AddOLEObject(context.Background(), OLEObjectSpec{
		Data: []byte("x"), ProgID: "Package", Width: 1, Height: 1, LinkManualUpdate: true,
	}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("manual embed err = %v", err)
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) {
		t.Fatal("rejected manual link left residue")
	}
}
