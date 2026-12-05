package chart

import (
	"errors"
	"strings"
	"testing"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

func mustPatchDoc(t *testing.T, xml string) (*xmlstore.XMLDocument, *xmlstore.NodeRecord) {
	t.Helper()
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	return doc, doc.Root()
}

func applyDataPatches(t *testing.T, doc *xmlstore.XMLDocument, patches []xmlstore.SpanPatch) string {
	t.Helper()
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		t.Fatalf("ApplyPatches: %v", err)
	}
	return string(out)
}

func parsePatched(t *testing.T, xml string) ChartData {
	t.Helper()
	doc, root := mustPatchDoc(t, xml)
	cd, err := ParseChartSpace(doc, root)
	if err != nil {
		t.Fatalf("ParseChartSpace: %v", err)
	}
	return cd
}

func removeElem(xml, open, close string, nth int) string {
	pos := 0
	for i := 0; i <= nth; i++ {
		p := strings.Index(xml[pos:], open)
		if p < 0 {
			return xml
		}
		pos += p
	}
	end := strings.Index(xml[pos:], close)
	if end < 0 {
		return xml
	}
	return xml[:pos] + xml[pos+end+len(close):]
}

func TestPatchChartDataPreservesForeignNodes(t *testing.T) {
	want := baseChartData(ChartBar)
	base, err := BuildChartSpaceXML(want, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	base = strings.Replace(base, `<c:idx val="0"/><c:order val="0"/>`,
		`<c:idx val="0"/><c:order val="0"/><c:dPt><c:idx val="0"/></c:dPt>`, 1)
	doc, root := mustPatchDoc(t, base)

	next := want
	next.Categories = []string{"A", "B", "C", "D"}
	next.Series = []ChartSeries{
		{Name: "S1", Values: []float64{1, 2, 3, 4}},
		{Name: "S2", Values: []float64{5, 6, 7, 8}},
	}
	patches, err := PatchChartData(doc, root, next, testSheetName)
	if err != nil {
		t.Fatalf("PatchChartData: %v", err)
	}
	out := applyDataPatches(t, doc, patches)
	if !strings.Contains(out, "<c:dPt>") {
		t.Error("c:dPt was not preserved")
	}
	got := parsePatched(t, out)
	if got.Title != want.Title || len(got.Categories) != 4 || len(got.Series) != 2 {
		t.Fatalf("patched data = %+v", got)
	}
	if got.Series[0].Name != "S1" || got.Series[0].Values[3] != 4 || got.Series[1].Values[0] != 5 {
		t.Errorf("series not updated: %+v", got.Series)
	}
	if !strings.Contains(out, "Sheet1!$A$2:$A$5") || !strings.Contains(out, "Sheet1!$C$2:$C$5") {
		t.Errorf("references not updated: %s", out)
	}
}

func TestPatchChartDataInsertsTitleTxAndCat(t *testing.T) {
	want := baseChartData(ChartLine)
	base, err := BuildChartSpaceXML(want, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	base = removeElem(base, "<c:title>", "</c:title>", 0)
	base = removeElem(base, "<c:tx>", "</c:tx>", 0)
	base = removeElem(base, "<c:cat>", "</c:cat>", 1)
	doc, root := mustPatchDoc(t, base)

	next := want
	next.Title = "新标题"
	next.Series[0].Name = "新系列"
	if _, err := PatchChartData(doc, root, next, testSheetName); err != nil {
		t.Fatalf("PatchChartData: %v", err)
	}
	// 直接检查片段构造分支；完整应用需保证插入点不重叠。
	patches, err := PatchChartData(doc, root, next, testSheetName)
	if err != nil {
		t.Fatalf("PatchChartData(2): %v", err)
	}
	out := applyDataPatches(t, doc, patches)
	got := parsePatched(t, out)
	if got.Title != "新标题" || got.Series[0].Name != "新系列" || len(got.Categories) != 3 {
		t.Fatalf("patched data = %+v", got)
	}
}

func TestPatchChartDataRemovesTitle(t *testing.T) {
	want := baseChartData(ChartBar)
	base, err := BuildChartSpaceXML(want, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	doc, root := mustPatchDoc(t, base)
	next := want
	next.Title = ""
	next.TitleRuns = nil
	patches, err := PatchChartData(doc, root, next, testSheetName)
	if err != nil {
		t.Fatalf("PatchChartData: %v", err)
	}
	out := applyDataPatches(t, doc, patches)
	if strings.Contains(out, "<c:title>") {
		t.Error("title was not removed")
	}
	if got := parsePatched(t, out); got.Title != "" {
		t.Errorf("title = %q, want empty", got.Title)
	}
}

func TestPatchChartDataScatterAndBubble(t *testing.T) {
	for _, typ := range []ChartType{ChartScatter, ChartBubble} {
		t.Run(typ.String(), func(t *testing.T) {
			want := baseChartData(typ)
			base, err := BuildChartSpaceXML(want, testSheetName, testCatAxID, testValAxID)
			if err != nil {
				t.Fatalf("BuildChartSpaceXML: %v", err)
			}
			doc, root := mustPatchDoc(t, base)
			next := want
			next.Series = []ChartSeries{
				{Name: "X1", XValues: []float64{1, 2, 3, 4}, Values: []float64{4, 3, 2, 1}},
				{Name: "X2", XValues: []float64{5, 6, 7, 8}, Values: []float64{8, 7, 6, 5}},
			}
			if typ == ChartBubble {
				next.Series[0].BubbleSizes = []float64{1, 1, 1, 1}
				next.Series[1].BubbleSizes = []float64{2, 2, 2, 2}
			}
			patches, err := PatchChartData(doc, root, next, testSheetName)
			if err != nil {
				t.Fatalf("PatchChartData: %v", err)
			}
			out := applyDataPatches(t, doc, patches)
			got := parsePatched(t, out)
			if len(got.Series) != 2 || len(got.Series[0].XValues) != 4 || got.Series[1].Values[3] != 5 {
				t.Fatalf("patched data = %+v", got)
			}
			if typ == ChartBubble && got.Series[1].BubbleSizes[3] != 2 {
				t.Errorf("bubble sizes = %+v", got.Series[1].BubbleSizes)
			}
		})
	}
}

func TestPatchChartDataErrors(t *testing.T) {
	buildXML := func(typ ChartType) string {
		x, err := BuildChartSpaceXML(baseChartData(typ), testSheetName, testCatAxID, testValAxID)
		if err != nil {
			t.Fatalf("BuildChartSpaceXML: %v", err)
		}
		return x
	}
	cases := []struct {
		name string
		xml  string
		data ChartData
		want error
	}{
		{"missing chart", `<c:chartSpace xmlns:c="` + nsChartML + `"/>`, baseChartData(ChartBar), ErrUnsupportedFormat},
		{"missing plotArea", `<c:chartSpace xmlns:c="` + nsChartML + `"><c:chart/></c:chartSpace>`, baseChartData(ChartBar), ErrUnsupportedFormat},
		{"no groups", `<c:chartSpace xmlns:c="` + nsChartML + `"><c:chart><c:plotArea/></c:chart></c:chartSpace>`, baseChartData(ChartBar), ErrUnsupportedFormat},
		{"type mismatch", buildXML(ChartBar), baseChartData(ChartLine), ErrUnsupportedFormat},
		{"unsupported group", buildXML(ChartPie) + "", baseChartData(ChartPie), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "unsupported group" {
				tc.xml = strings.Replace(tc.xml, `</c:plotArea>`, `<c:lineChart/></c:plotArea>`, 1)
			}
			doc, root := mustPatchDoc(t, tc.xml)
			_, err := PatchChartData(doc, root, tc.data, testSheetName)
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if tc.name == "unsupported group" && err == nil {
				t.Fatal("unsupported group should fail")
			}
		})
	}

	base := buildXML(ChartBar)
	doc, root := mustPatchDoc(t, base)
	empty := baseChartData(ChartBar)
	empty.Categories = nil
	if _, err := PatchChartData(doc, root, empty, testSheetName); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("empty range err = %v", err)
	}

	next := baseChartData(ChartBar)
	next.Series = next.Series[:1]
	if _, err := PatchChartData(doc, root, next, testSheetName); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("series mismatch err = %v", err)
	}

	next = baseChartData(ChartBar)
	next.LineSeries = []ChartSeries{{Name: "L", Values: []float64{1, 2, 3}}}
	if _, err := PatchChartData(doc, root, next, testSheetName); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("missing group err = %v", err)
	}

	noVal := removeElem(base, "<c:val>", "</c:val>", 0)
	doc, root = mustPatchDoc(t, noVal)
	if _, err := PatchChartData(doc, root, baseChartData(ChartBar), testSheetName); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("missing val err = %v", err)
	}

	scatter := buildXML(ChartScatter)
	noX := removeElem(scatter, "<c:xVal>", "</c:xVal>", 0)
	doc, root = mustPatchDoc(t, noX)
	if _, err := PatchChartData(doc, root, baseChartData(ChartScatter), testSheetName); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("missing xVal err = %v", err)
	}
}

func TestPatchChartDataTitleFastPaths(t *testing.T) {
	want := baseChartData(ChartBar)
	base, err := BuildChartSpaceXML(want, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	doc, root := mustPatchDoc(t, base)
	patches, err := titlePatches(doc, childOfKind(doc, root, nsChartML, "chart", 0), want)
	if err != nil {
		t.Fatalf("titlePatches(same title): %v", err)
	}
	if len(patches) != 0 {
		t.Errorf("same title should produce no patches, got %d", len(patches))
	}

	noTitle := removeElem(base, "<c:title>", "</c:title>", 0)
	doc, root = mustPatchDoc(t, noTitle)
	next := want
	next.Title = ""
	next.TitleRuns = nil
	patches, err = titlePatches(doc, childOfKind(doc, root, nsChartML, "chart", 0), next)
	if err != nil {
		t.Fatalf("titlePatches(no title): %v", err)
	}
	if len(patches) != 0 {
		t.Errorf("empty title should produce no patch, got %d", len(patches))
	}
}

func TestPatchChartDataBuildErrors(t *testing.T) {
	if _, err := buildSeriesTx("\x00", "Sheet1!$B$1"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("buildSeriesTx bad name err = %v", err)
	}
	if _, err := buildCatContainer("Sheet1!$A$2:$A$2", []string{"\x00"}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("buildCatContainer bad category err = %v", err)
	}
	if _, err := buildNumContainer("val", "Sheet1!$B$2:$B$2", []float64{1}, "\x00"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("buildNumContainer bad format err = %v", err)
	}
}

func TestNumFormatCodeNumLit(t *testing.T) {
	doc, err := xmlstore.Index([]byte(`<c:val xmlns:c="` + nsChartML + `"><c:numLit><c:formatCode>0.0%</c:formatCode><c:ptCount val="1"/></c:numLit></c:val>`))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if got := numFormatCode(doc, doc.Root()); got != "0.0%" {
		t.Errorf("numFormatCode = %q, want 0.0%%", got)
	}
	if got := numFormatCode(doc, nil); got != "" {
		t.Errorf("numFormatCode(nil) = %q, want empty", got)
	}
}

func TestInsertBeforeOrAppend(t *testing.T) {
	doc, err := xmlstore.Index([]byte(`<c:ser xmlns:c="` + nsChartML + `"><c:idx val="0"/><c:order val="0"/></c:ser>`))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	root := doc.Root()
	if _, err := insertBeforeOrAppend(root, nil, `<c:tx/>`); err != nil {
		t.Errorf("append: %v", err)
	}
	if _, err := insertBeforeOrAppend(root, firstSeriesAnchor(doc, root), `<c:tx/>`); err != nil {
		t.Errorf("insert: %v", err)
	}
}

func TestPatchChartDataScatterWithoutSeries(t *testing.T) {
	base, err := BuildChartSpaceXML(baseChartData(ChartScatter), testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	doc, root := mustPatchDoc(t, base)
	cd := baseChartData(ChartScatter)
	cd.Series = nil
	if _, err := PatchChartData(doc, root, cd, testSheetName); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("empty scatter series err = %v", err)
	}
}
