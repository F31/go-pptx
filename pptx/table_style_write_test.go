package pptx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTableSetStyleIDAndFlags(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 2000000, Height: 1000000,
		Rows: [][]string{{"A", "B"}, {"C", "D"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	const styleID = "{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}"
	if err := tb.SetStyleID(styleID); err != nil {
		t.Fatalf("SetStyleID: %v", err)
	}
	flags := TableStyleFlags{
		FirstRow: ToggleOn, LastRow: ToggleOff,
		FirstCol: ToggleOn, LastCol: ToggleOff,
		BandRow: ToggleOn, BandCol: ToggleOn,
	}
	if err := tb.SetStyleFlags(flags); err != nil {
		t.Fatalf("SetStyleFlags: %v", err)
	}
	if got, err := tb.StyleID(); err != nil || got != styleID {
		t.Fatalf("StyleID = %q, %v", got, err)
	}
	if got, err := tb.StyleFlags(); err != nil || got != flags {
		t.Fatalf("StyleFlags = %+v, %v; want %+v", got, err, flags)
	}
	raw, _ := PartBytes(p, PartName(s.PartName()))
	xml := string(raw)
	for _, want := range []string{
		`<a:tableStyleId>` + styleID + `</a:tableStyleId>`,
		`firstRow="1"`, `bandRow="1"`, `lastRow="0"`, `firstCol="1"`, `bandCol="1"`, `lastCol="0"`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("table XML missing %q", want)
		}
	}

	reopened := tableWriteReopen(t, p)
	defer reopened.Close()
	s2, _ := reopened.Slide(0)
	tb2 := tableFromSlide(t, s2)
	if got, err := tb2.StyleID(); err != nil || got != styleID {
		t.Fatalf("reopened StyleID = %q, %v", got, err)
	}
	if got, err := tb2.StyleFlags(); err != nil || got != flags {
		t.Fatalf("reopened StyleFlags = %+v, %v; want %+v", got, err, flags)
	}

	if err := tb.SetStyleID(""); err != nil {
		t.Fatalf("clear StyleID: %v", err)
	}
	if got, err := tb.StyleID(); err != nil || got != "" {
		t.Fatalf("cleared StyleID = %q, %v", got, err)
	}
	if err := tb.SetStyleFlags(TableStyleFlags{}); err != nil {
		t.Fatalf("clear StyleFlags: %v", err)
	}
	if got, err := tb.StyleFlags(); err != nil || got != (TableStyleFlags{}) {
		t.Fatalf("cleared StyleFlags = %+v, %v", got, err)
	}
	raw, _ = PartBytes(p, PartName(s.PartName()))
	xml = string(raw)
	if strings.Contains(xml, "<a:tableStyleId>") {
		t.Error("cleared table style id still present")
	}
	for _, attr := range []string{`firstRow=`, `bandRow=`, `lastRow=`, `firstCol=`, `bandCol=`, `lastCol=`} {
		if strings.Contains(xml, attr) {
			t.Errorf("cleared flag %s still present", attr)
		}
	}
}

func TestTableSetStyleIDRejectsInvalid(t *testing.T) {
	p, s := createSlide(t)
	defer p.Close()
	tb, err := s.AddTable(context.Background(), TableSpec{
		X: 0, Y: 0, Width: 100, Height: 100,
		Rows: [][]string{{"A"}},
	})
	if err != nil {
		t.Fatalf("AddTable: %v", err)
	}
	before, _ := PartBytes(p, PartName(s.PartName()))
	rev := p.Revision()
	for _, id := range []string{"not-a-guid", "{XYZ}", "5C22544A-7EE6-4342-B048-85BDC9FD1C3A"} {
		if err := tb.SetStyleID(id); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("SetStyleID(%q) err = %v, want ErrInvalidArgument", id, err)
		}
	}
	after, _ := PartBytes(p, PartName(s.PartName()))
	if string(before) != string(after) || rev != p.Revision() {
		t.Fatal("invalid style id left residue")
	}
}

func TestTableSetStyleLegacyAttrAndMissingPr(t *testing.T) {
	const oldID = "{11111111-1111-1111-1111-111111111111}"
	const newID = "{22222222-2222-2222-2222-222222222222}"
	rows := tableRow("500", tableCell("", "A"))
	legacy := tableDeck(t, tableFrame("4", ` tableStyleId="`+oldID+`" firstRow="on"`, []string{"1000"}, rows), "")
	defer legacy.Close()
	tb := firstTable(t, legacy)
	if got, err := tb.StyleID(); err != nil || got != oldID {
		t.Fatalf("legacy StyleID = %q, %v", got, err)
	}
	if err := tb.SetStyleID(newID); err != nil {
		t.Fatalf("SetStyleID legacy: %v", err)
	}
	raw, _ := PartBytes(legacy, PartName(tb.part))
	xml := string(raw)
	if strings.Contains(xml, `tableStyleId="`) {
		t.Error("legacy tableStyleId attr was not dropped")
	}
	if !strings.Contains(xml, `<a:tableStyleId>`+newID+`</a:tableStyleId>`) {
		t.Error("new tableStyleId child missing")
	}

	noPr := tableDeck(t, strings.Replace(
		tableFrame("4", "", []string{"1000"}, rows), `<a:tblPr/>`, "", 1), "")
	defer noPr.Close()
	tb2 := firstTable(t, noPr)
	if err := tb2.SetStyleFlags(TableStyleFlags{FirstRow: ToggleOn, BandCol: ToggleOn}); err != nil {
		t.Fatalf("SetStyleFlags missing tblPr: %v", err)
	}
	if err := tb2.SetStyleID(newID); err != nil {
		t.Fatalf("SetStyleID missing tblPr: %v", err)
	}
	if got, err := tb2.StyleFlags(); err != nil || got.FirstRow != ToggleOn || got.BandCol != ToggleOn {
		t.Fatalf("missing-tblPr StyleFlags = %+v, %v", got, err)
	}
	if got, err := tb2.StyleID(); err != nil || got != newID {
		t.Fatalf("missing-tblPr StyleID = %q, %v", got, err)
	}
}
