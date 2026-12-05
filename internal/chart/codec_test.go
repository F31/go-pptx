package chart

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// ADR-017 第三批归属测试：build / parse / validate / workbook 四组实现搬到
// internal/chart 后，根包只经公共 API 间接执行它们，per-package 覆盖率不
// 归属。本文件直接对本包实现做往返与分支断言，恢复归属并锁死 byte 级
// 确定性（B1 金样比对的前提）。

const (
	testSheetName = "Sheet1"
	testCatAxID   = 100000001
	testValAxID   = 100000002
)

func baseChartData(typ ChartType) ChartData {
	cd := ChartData{
		Type:       typ,
		Title:      `A&B <营收> «Q»`,
		Categories: []string{"Q1", "Q2", "Q3"},
		Series: []ChartSeries{
			{Name: "系列<1>", Values: []float64{10, 20.5, 15}},
			{Name: "2026", Values: []float64{5, 25, 35}},
		},
	}
	if typ == ChartScatter || typ == ChartBubble {
		cd.Categories = nil
		cd.Series[0].XValues = []float64{1, 2, 3}
		cd.Series[1].XValues = []float64{1.5, 2.5, 3.5}
	}
	if typ == ChartBubble {
		cd.Series[0].BubbleSizes = []float64{2, 3, 4}
		cd.Series[1].BubbleSizes = []float64{1, 2, 3}
	}
	return cd
}

// TestBuildParseRoundTrip 对三类图表做 build → Index → Parse 往返，
// 断言类型/标题（实体解码）/类别/系列名/系列值全部保真，且生成的
// chartSpace 通过本包 canonical 判定（自洽性）。
func TestBuildParseRoundTrip(t *testing.T) {
	for _, typ := range []ChartType{ChartBar, ChartLine, ChartPie, ChartDoughnut, ChartArea, ChartRadar, ChartBar3D, ChartScatter, ChartBubble} {
		t.Run(typ.String(), func(t *testing.T) {
			want := baseChartData(typ)
			xml, err := BuildChartSpaceXML(want, testSheetName, testCatAxID, testValAxID)
			if err != nil {
				t.Fatalf("BuildChartSpaceXML: %v", err)
			}
			// 确定性：同输入两次构建字节一致（B1 金样前提）。
			xml2, err := BuildChartSpaceXML(want, testSheetName, testCatAxID, testValAxID)
			if err != nil {
				t.Fatalf("BuildChartSpaceXML(2): %v", err)
			}
			if xml != xml2 {
				t.Fatal("BuildChartSpaceXML not deterministic")
			}

			doc, err := xmlstore.Index([]byte(xml))
			if err != nil {
				t.Fatalf("Index: %v", err)
			}
			root := doc.Root()
			if root.Namespace != nsChartML || root.Local() != "chartSpace" {
				t.Fatalf("root = %q %q, want c:chartSpace", root.Namespace, root.Local())
			}
			if !IsCanonical(doc, root) {
				t.Fatal("generated chartSpace is not canonical")
			}

			got, err := ParseChartSpace(doc, root)
			if err != nil {
				t.Fatalf("ParseChartSpace: %v", err)
			}
			if got.Type != want.Type || got.Title != want.Title {
				t.Errorf("type/title = %v/%q, want %v/%q", got.Type, got.Title, want.Type, want.Title)
			}
			if strings.Join(got.Categories, ",") != strings.Join(want.Categories, ",") {
				t.Errorf("categories = %v, want %v", got.Categories, want.Categories)
			}
			if len(got.Series) != 2 {
				t.Fatalf("series count = %d, want 2", len(got.Series))
			}
			for i := range want.Series {
				if got.Series[i].Name != want.Series[i].Name {
					t.Errorf("series[%d].Name = %q, want %q", i, got.Series[i].Name, want.Series[i].Name)
				}
				if len(got.Series[i].Values) != len(want.Series[i].Values) {
					t.Fatalf("series[%d] values len = %d, want %d", i, len(got.Series[i].Values), len(want.Series[i].Values))
				}
				for j := range want.Series[i].Values {
					if got.Series[i].Values[j] != want.Series[i].Values[j] {
						t.Errorf("series[%d].Values[%d] = %v, want %v", i, j, got.Series[i].Values[j], want.Series[i].Values[j])
					}
				}
			}
		})
	}
}

// TestBuildParseExtras 覆盖 CHART-02 扩展往返：数据标签 / 误差线 / 趋势线 /
// 值轴 logBase 与 Min-Max / 日期类别轴。
func TestBuildParseExtras(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.DataLabel = &ChartDataLabel{Show: true, Position: "outT"}
	cd.Axes = &ChartAxisOptions{ValueLogBase: 10, Min: NewOptional(0.0), Max: NewOptional(1000.0)}
	cd.Series[0].ErrorBars = &ChartErrorBars{Type: ChartErrFixed, Value: 2.5, Direction: "both", NoEndCap: true}
	cd.Series[0].Trendline = &ChartTrendline{
		Type: ChartTrendPolynomial, Order: 3, DisplayEq: true, DisplayRSq: true,
		Name: "拟合", SetIntercept: true, Intercept: 1.5,
	}

	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil {
		t.Fatalf("ParseChartSpace: %v", err)
	}
	if got.DataLabel == nil || !got.DataLabel.Show || got.DataLabel.Position != "outT" {
		t.Errorf("DataLabel = %+v, want Show/outT", got.DataLabel)
	}
	if got.Axes == nil || got.Axes.ValueLogBase != 10 ||
		!got.Axes.Min.Set || got.Axes.Min.Value != 0 ||
		!got.Axes.Max.Set || got.Axes.Max.Value != 1000 {
		t.Errorf("Axes = %+v, want logBase=10 min=0 max=1000", got.Axes)
	}
	eb := got.Series[0].ErrorBars
	if eb == nil || eb.Type != ChartErrFixed || eb.Value != 2.5 || eb.Direction != "both" || !eb.NoEndCap {
		t.Errorf("ErrorBars = %+v", eb)
	}
	tr := got.Series[0].Trendline
	if tr == nil || tr.Type != ChartTrendPolynomial || !tr.DisplayEq || !tr.DisplayRSq ||
		tr.Name != "拟合" || !tr.SetIntercept || tr.Intercept != 1.5 {
		t.Errorf("Trendline = %+v", tr)
	}

	// 日期类别轴：CategoryAsDate=true → 生成 c:dateAx，读回应为 true。
	dateCD := baseChartData(ChartLine)
	dateCD.Axes = &ChartAxisOptions{CategoryAsDate: true}
	xml, err = BuildChartSpaceXML(dateCD, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML(date): %v", err)
	}
	if !strings.Contains(xml, "<c:dateAx>") {
		t.Errorf("CategoryAsDate did not emit c:dateAx:\n%s", xml)
	}
	doc, err = xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index(date): %v", err)
	}
	got, err = ParseChartSpace(doc, doc.Root())
	if err != nil {
		t.Fatalf("ParseChartSpace(date): %v", err)
	}
	if got.Axes == nil || !got.Axes.CategoryAsDate {
		t.Errorf("Axes.CategoryAsDate = %+v, want true", got.Axes)
	}
}

// TestParseChartSpaceErrors 覆盖缺 c:chart / 缺 c:plotArea / 无受限图表组。
func TestParseChartSpaceErrors(t *testing.T) {
	cases := []struct {
		name string
		xml  string
		want error
	}{
		{"missing-chart", `<c:chartSpace xmlns:c="` + testChartNS + `"/>`, ErrUnsupportedFormat},
		{"missing-plotArea", `<c:chartSpace xmlns:c="` + testChartNS + `"><c:chart/></c:chartSpace>`, ErrUnsupportedFormat},
		{"no-supported-group",
			`<c:chartSpace xmlns:c="` + testChartNS + `"><c:chart><c:plotArea><c:treemapChart/></c:plotArea></c:chart></c:chartSpace>`,
			ErrUnsupportedFormat},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := xmlstore.Index([]byte(tc.xml))
			if err != nil {
				t.Fatalf("Index: %v", err)
			}
			_, err = ParseChartSpace(doc, doc.Root())
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want errors.Is %v", err, tc.want)
			}
			var be *BuildError
			if !errors.As(err, &be) {
				t.Fatalf("err type = %T, want *BuildError", err)
			}
			if be.Error() == "" || be.Unwrap() != tc.want {
				t.Errorf("BuildError Error()=%q Unwrap()=%v", be.Error(), be.Unwrap())
			}
		})
	}
}

// TestValidateChartDataBranches 覆盖 ValidateChartData 全部分支（含子校验
// 的注解路径），断言统一以 ErrInvalidArgument 暴露。
func TestValidateChartDataBranches(t *testing.T) {
	valid := baseChartData(ChartBar)
	if err := ValidateChartData(valid, "AddChart"); err != nil {
		t.Fatalf("valid rejected: %v", err)
	}

	mutate := func(f func(cd *ChartData)) ChartData {
		cd := baseChartData(ChartBar)
		f(&cd)
		return cd
	}
	cases := []struct {
		name string
		cd   ChartData
	}{
		{"unknown-type", mutate(func(cd *ChartData) { cd.Type = ChartType(99) })},
		{"no-categories", mutate(func(cd *ChartData) { cd.Categories = nil })},
		{"no-series", mutate(func(cd *ChartData) { cd.Series = nil })},
		{"value-count-mismatch", mutate(func(cd *ChartData) { cd.Series[0].Values = []float64{1} })},
		{"nan-value", mutate(func(cd *ChartData) { cd.Series[0].Values[0] = math.NaN() })},
		{"inf-value", mutate(func(cd *ChartData) { cd.Series[0].Values[0] = math.Inf(1) })},
		{"pie-error-bars", func() ChartData {
			cd := baseChartData(ChartPie)
			cd.Series[0].ErrorBars = &ChartErrorBars{Type: ChartErrFixed, Value: 1, Direction: "both"}
			return cd
		}()},
		{"pie-trendline", func() ChartData {
			cd := baseChartData(ChartPie)
			cd.Series[0].Trendline = &ChartTrendline{Type: ChartTrendLinear}
			return cd
		}()},
		{"series-errorbars-invalid", mutate(func(cd *ChartData) {
			cd.Series[0].ErrorBars = &ChartErrorBars{Type: ChartErrFixed, Value: -1, Direction: "both"}
		})},
		{"series-trendline-invalid", mutate(func(cd *ChartData) {
			cd.Series[0].Trendline = &ChartTrendline{Type: ChartTrendPolynomial, Order: 1}
		})},
		{"datalabel-invalid", mutate(func(cd *ChartData) {
			cd.DataLabel = &ChartDataLabel{Show: true, Position: "diagonal"}
		})},
		{"axes-invalid", mutate(func(cd *ChartData) { cd.Axes = &ChartAxisOptions{ValueLogBase: 1} })},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateChartData(tc.cd, "AddChart")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("err = %v, want ErrInvalidArgument", err)
			}
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("err type = %T, want *ValidationError", err)
			}
			if ve.Error() == "" || ve.Unwrap() == nil {
				t.Errorf("ValidationError Error()=%q Unwrap()=%v", ve.Error(), ve.Unwrap())
			}
		})
	}
}

// TestValidateSubValidators 直接覆盖四个子校验器的边界。
func TestValidateSubValidators(t *testing.T) {
	// DataLabel：Show=false 短路；合法位置通过；白名单外拒绝。
	if err := ValidateDataLabel(ChartDataLabel{Show: false, Position: "bogus"}, "op"); err != nil {
		t.Errorf("Show=false must skip validation: %v", err)
	}
	if err := ValidateDataLabel(ChartDataLabel{Show: true, Position: "ctr"}, "op"); err != nil {
		t.Errorf("valid position rejected: %v", err)
	}
	if err := ValidateDataLabel(ChartDataLabel{Show: true, Position: "x"}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("bad position = %v, want ErrInvalidArgument", err)
	}
	// 空 Position 视为默认，通过。
	if err := ValidateDataLabel(ChartDataLabel{Show: true}, "op"); err != nil {
		t.Errorf("empty position rejected: %v", err)
	}

	// ErrorBars：四类型 + 非法类型 + 非法方向 + percentage 越界。
	for _, ok := range []ChartErrorBars{
		{Type: ChartErrStandardDeviation},
		{Type: ChartErrStandardError, Direction: "plus"},
		{Type: ChartErrFixed, Value: 0, Direction: "minus"},
		{Type: ChartErrPercentage, Value: 1000, Direction: "both"},
	} {
		if err := ValidateErrorBars(ok, "op"); err != nil {
			t.Errorf("valid errBars %+v rejected: %v", ok, err)
		}
	}
	if err := ValidateErrorBars(ChartErrorBars{Type: ChartErrorType(9)}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("bad type = %v", err)
	}
	if err := ValidateErrorBars(ChartErrorBars{Type: ChartErrFixed, Value: -0.5}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("negative fixed = %v", err)
	}
	if err := ValidateErrorBars(ChartErrorBars{Type: ChartErrPercentage, Value: 1001}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("percentage > 1000 = %v", err)
	}
	if err := ValidateErrorBars(ChartErrorBars{Type: ChartErrFixed, Value: 1, Direction: "sideways"}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("bad direction = %v", err)
	}

	// Trendline：合法 6 类型；poly 阶数越界；movingAvg 周期不足。
	for _, tl := range []ChartTrendline{
		{Type: ChartTrendLinear},
		{Type: ChartTrendLogarithmic},
		{Type: ChartTrendExponential},
		{Type: ChartTrendPolynomial, Order: 6},
		{Type: ChartTrendPower},
		{Type: ChartTrendMovingAverage, Period: 2},
	} {
		if err := ValidateTrendline(tl, "op"); err != nil {
			t.Errorf("valid trendline %+v rejected: %v", tl, err)
		}
	}
	if err := ValidateTrendline(ChartTrendline{Type: ChartTrendType(42)}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("bad trend type = %v", err)
	}
	if err := ValidateTrendline(ChartTrendline{Type: ChartTrendPolynomial, Order: 7}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("poly order 7 = %v", err)
	}
	if err := ValidateTrendline(ChartTrendline{Type: ChartTrendMovingAverage, Period: 1}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("movingAvg period 1 = %v", err)
	}

	// AxisOptions：logBase 0/2..32 合法；1 与 33 拒绝；Min>Max 拒绝。
	if err := ValidateAxisOptions(ChartAxisOptions{ValueLogBase: 2, Position: "l"}, "op"); err != nil {
		t.Errorf("valid axes rejected: %v", err)
	}
	if err := ValidateAxisOptions(ChartAxisOptions{ValueLogBase: 33}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("logBase 33 = %v", err)
	}
	if err := ValidateAxisOptions(ChartAxisOptions{Position: "up"}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("bad axPos = %v", err)
	}
	badRange := ChartAxisOptions{Min: NewOptional(10.0), Max: NewOptional(1.0)}
	if err := ValidateAxisOptions(badRange, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("Min>Max = %v", err)
	}
}

// TestFragmentBuilders 直接覆盖 5 个 fragment 构造器（含空/短路分支）。
func TestFragmentBuilders(t *testing.T) {
	if frag, err := BuildChartDataLabelFragment(ChartDataLabel{Show: false}); err != nil || frag != "" {
		t.Errorf("Show=false frag = %q %v, want empty", frag, err)
	}
	frag, err := BuildChartDataLabelFragment(ChartDataLabel{Show: true, Position: "outB"})
	if err != nil {
		t.Fatalf("DataLabel frag: %v", err)
	}
	if !strings.Contains(frag, `<c:dLblPos val="outB"/>`) || !strings.Contains(frag, `<c:showVal val="1"/>`) {
		t.Errorf("DataLabel frag = %q", frag)
	}

	// errBars：默认方向 both；固定值写 c:val；noEndCap 写 1。
	frag, err = BuildErrBarsFragment(ChartErrorBars{Type: ChartErrFixed, Value: 3.25, NoEndCap: true})
	if err != nil {
		t.Fatalf("ErrBars frag: %v", err)
	}
	if !strings.Contains(frag, `<c:errDir val="both"/>`) ||
		!strings.Contains(frag, `<c:errBarType val="fixed"/>`) ||
		!strings.Contains(frag, `<c:val val="3.25"/>`) ||
		!strings.Contains(frag, `<c:noEndCap val="1"/>`) {
		t.Errorf("ErrBars frag = %q", frag)
	}
	// stdDev 不写 val。
	frag, err = BuildErrBarsFragment(ChartErrorBars{Type: ChartErrStandardDeviation, Direction: "minus"})
	if err != nil {
		t.Fatalf("ErrBars(stdDev) frag: %v", err)
	}
	if strings.Contains(frag, "<c:val ") {
		t.Errorf("stdDev must not write c:val: %q", frag)
	}

	// trendline：名称转义 + dispEQ/RSq + intercept。
	frag, err = BuildTrendlineFragment(ChartTrendline{
		Type: ChartTrendLinear, Name: "a&b", DisplayEq: true, DisplayRSq: true,
		SetIntercept: true, Intercept: 2.5,
	})
	if err != nil {
		t.Fatalf("Trendline frag: %v", err)
	}
	if !strings.Contains(frag, `<c:name val="a&amp;b"/>`) ||
		!strings.Contains(frag, `<c:trendlineType val="linear"/>`) ||
		!strings.Contains(frag, `<c:dispEq val="1"/>`) ||
		!strings.Contains(frag, `<c:dispRSqr val="1"/>`) ||
		!strings.Contains(frag, `<c:intercept val="2.5"/>`) {
		t.Errorf("Trendline frag = %q", frag)
	}
	// 无名 → 不写 c:name。
	frag, err = BuildTrendlineFragment(ChartTrendline{Type: ChartTrendMovingAverage, Period: 3})
	if err != nil {
		t.Fatalf("Trendline(no name) frag: %v", err)
	}
	if strings.Contains(frag, "<c:name ") {
		t.Errorf("empty name must not write c:name: %q", frag)
	}

	// 类别轴：默认 catAx + axPos b；CategoryAsDate → dateAx；Position 覆盖。
	catGot, catErr := BuildCatOrDateAxFragment(ChartAxisOptions{}, 7, 8)
	if catErr != nil || !strings.Contains(catGot, "<c:catAx>") ||
		!strings.Contains(catGot, `<c:axPos val="b"/>`) ||
		!strings.Contains(catGot, `<c:axId val="7"/>`) ||
		!strings.Contains(catGot, `<c:crossAx val="8"/>`) {
		t.Errorf("catAx frag = %q, %v", catGot, catErr)
	}
	dateGot, dateErr := BuildCatOrDateAxFragment(ChartAxisOptions{CategoryAsDate: true, Position: "t"}, 7, 8)
	if dateErr != nil || !strings.Contains(dateGot, "<c:dateAx>") ||
		!strings.Contains(dateGot, `<c:axPos val="t"/>`) {
		t.Errorf("dateAx frag = %q, %v", dateGot, dateErr)
	}

	// 值轴：logBase 在 orientation 前；Min/Max 按 Set 写入；Position 覆盖。
	got, err := BuildValAxFragment(ChartAxisOptions{
		ValueLogBase: 10, Min: NewOptional(0.0), Max: NewOptional(100.0), Position: "r",
	}, 7, 8)
	if err != nil {
		t.Fatalf("BuildValAxFragment: %v", err)
	}
	// ChartNumber 用 strconv 'g',-1（HEAD 历史行为）→ 0.0 输出 "0"、100.0 输出 "100"。
	if !strings.Contains(got, `<c:logBase val="10"/>`) ||
		!strings.Contains(got, `<c:min val="0"/>`) ||
		!strings.Contains(got, `<c:max val="100"/>`) ||
		!strings.Contains(got, `<c:axPos val="r"/>`) {
		t.Errorf("valAx frag = %q", got)
	}
	if i, j := strings.Index(got, "<c:logBase"), strings.Index(got, "<c:orientation"); i < 0 || j < 0 || i > j {
		t.Errorf("logBase must precede orientation: %q", got)
	}
	// 零值 → 不写 logBase/min/max。
	zeroGot, zeroErr := BuildValAxFragment(ChartAxisOptions{}, 7, 8)
	if zeroErr != nil || strings.Contains(zeroGot, "logBase") ||
		strings.Contains(zeroGot, "<c:min ") || strings.Contains(zeroGot, "<c:max ") {
		t.Errorf("zero axes must omit extensions: %q, %v", zeroGot, zeroErr)
	}
}

// TestBuildChartWorkbookBytes 覆盖 xlsx 包装配：条目顺序、内容、确定性、
// 关系命名空间声明（xmlns:r 缺失会使 r:id 成为未定义前缀）。
func TestBuildChartWorkbookBytes(t *testing.T) {
	book := ChartDataBook{
		SheetName:  testSheetName,
		Categories: []string{"Q1", "Q2"},
		Series: []ChartSeries{
			{Name: "A&B", Values: []float64{1, 2.5}},
			{Name: "B", Values: []float64{3, 4}},
		},
	}
	out, err := BuildChartWorkbookXML(book, testSheetName)
	if err != nil {
		t.Fatalf("BuildChartWorkbookXML: %v", err)
	}
	out2, err := BuildChartWorkbookXML(book, testSheetName)
	if err != nil {
		t.Fatalf("BuildChartWorkbookXML(2): %v", err)
	}
	if !bytes.Equal(out, out2) {
		t.Fatal("workbook build not deterministic")
	}

	zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	wantOrder := []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"xl/workbook.xml",
		"xl/_rels/workbook.xml.rels",
		"xl/worksheets/sheet1.xml",
	}
	if len(zr.File) != len(wantOrder) {
		t.Fatalf("entries = %d, want %d", len(zr.File), len(wantOrder))
	}
	for i, want := range wantOrder {
		if zr.File[i].Name != want {
			t.Errorf("entry[%d] = %q, want %q", i, zr.File[i].Name, want)
		}
	}
	read := func(name string) string {
		t.Helper()
		for _, f := range zr.File {
			if f.Name != name {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("open %s: %v", name, err)
			}
			defer rc.Close()
			b, err := io.ReadAll(rc)
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			return string(b)
		}
		t.Fatalf("entry %s not found", name)
		return ""
	}
	// workbook.xml 必须声明 r 前缀（<sheet r:id="..."/> 依赖它）。
	wbXML := read("xl/workbook.xml")
	if !strings.Contains(wbXML, `xmlns:r="`+nsOfficeDocument+`"`) {
		t.Errorf("xl/workbook.xml missing xmlns:r declaration:\n%s", wbXML)
	}
	if !strings.Contains(wbXML, `<sheet name="`+testSheetName+`" sheetId="1" r:id="rId1"/>`) {
		t.Errorf("xl/workbook.xml sheet entry unexpected:\n%s", wbXML)
	}
	sheet := read("xl/worksheets/sheet1.xml")
	for _, want := range []string{
		`<c r="B1" t="inlineStr"><is><t xml:space="preserve">A&amp;B</t></is></c>`,
		`<c r="C1" t="inlineStr"><is><t xml:space="preserve">B</t></is></c>`,
		`<c r="A2" t="inlineStr"><is><t xml:space="preserve">Q1</t></is></c>`,
		`<c r="B2"><v>1</v></c>`,
		`<c r="C2"><v>3</v></c>`,
	} {
		if !strings.Contains(sheet, want) {
			t.Errorf("sheet1.xml missing %s:\n%s", want, sheet)
		}
	}
}

// TestXmlUnescapeEntities 验证 internal/chart 自有的 XML 实体解码副本
// （与根包 textutil.XmlUnescape 保持字节级一致；改动任一侧须同步另一侧）。
func TestXmlUnescapeEntities(t *testing.T) {
	cases := []struct{ in, want string }{
		{"plain", "plain"},
		{"a&amp;b", "a&b"},
		{"&lt;x&gt;", "<x>"},
		{"&quot;q&quot;", `"q"`},
		{"&apos;", "'"},
		{"&#65;&#66;", "AB"},
		{"&#x4E2D;", "中"},
		{"&#X41;", "A"},
		{"&unknown;", "&unknown;"}, // 未知命名实体原样保留
		{"trailing&", "trailing&"}, // 无分号的 & 原样保留
		{"&#xZZ;", "&#xZZ;"},       // 非法十六进制原样保留
		{"&#;", "&#;"},             // 空数字引用原样保留
	}
	for _, tc := range cases {
		if got := xmlUnescape(tc.in); got != tc.want {
			t.Errorf("xmlUnescape(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBuildChartSheetScatter(t *testing.T) {
	book := ChartDataBook{Series: []ChartSeries{{Name: "S", XValues: []float64{1.5, 2.5}, Values: []float64{3, 4}}}}
	sheet, err := BuildChartSheetXML(book, testSheetName)
	if err != nil {
		t.Fatalf("BuildChartSheetXML: %v", err)
	}
	for _, want := range []string{`<c r="A2"><v>1.5</v></c>`, `<c r="A3"><v>2.5</v></c>`, `<c r="B3"><v>4</v></c>`} {
		if !strings.Contains(sheet, want) {
			t.Errorf("sheet missing %s:\n%s", want, sheet)
		}
	}
}

func TestValidateChartDataScatterLength(t *testing.T) {
	cd := ChartData{Type: ChartScatter, Series: []ChartSeries{{Name: "S", XValues: []float64{1}, Values: []float64{2, 3}}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected length mismatch error")
	}
}

func TestSerNumericBranches(t *testing.T) {
	xml := `<c:chartSpace xmlns:c="` + testChartNS + `"><c:chart><c:plotArea><c:scatterChart><c:ser>` +
		`<c:xVal><c:numLit><c:pt idx="0"><c:v>1.5</c:v></c:pt><c:pt idx="1"><c:v>bad</c:v></c:pt></c:numLit></c:xVal>` +
		`<c:yVal><c:numLit><c:pt idx="0"><c:v>2</c:v></c:pt></c:numLit></c:yVal>` +
		`</c:ser></c:scatterChart></c:plotArea></c:chart></c:chartSpace>`
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	var serNode *xmlstore.NodeRecord
	var walk func(n *xmlstore.NodeRecord)
	walk = func(n *xmlstore.NodeRecord) {
		if n.Local() == "ser" {
			serNode = n
		}
		for _, cid := range n.Children {
			walk(doc.Node(cid))
		}
	}
	walk(doc.Root())
	if serNode == nil {
		t.Fatal("ser not found")
	}
	if got := SerNumeric(doc, serNode, "xVal"); len(got) != 2 || got[0] != 1.5 || got[1] != 0 {
		t.Fatalf("xVal = %v", got)
	}
	if got := SerNumeric(doc, serNode, "missing"); got != nil {
		t.Fatalf("missing = %v", got)
	}
}

func TestCanonicalView3DRejectsUnknownChild(t *testing.T) {
	doc, err := xmlstore.Index([]byte(`<c:chartSpace xmlns:c="` + testChartNS + `"><c:chart><c:view3D><c:bad/></c:view3D><c:plotArea><c:bar3DChart><c:barDir val="col"/><c:grouping val="clustered"/><c:ser><c:val><c:numLit><c:pt idx="0"><c:v>1</c:v></c:pt></c:numLit></c:val></c:ser><c:axId val="1"/><c:axId val="2"/></c:bar3DChart><c:catAx><c:axId val="1"/></c:catAx><c:valAx><c:axId val="2"/></c:valAx></c:plotArea></c:chart></c:chartSpace>`))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if IsCanonical(doc, doc.Root()) {
		t.Fatal("view3D with unknown child must be non-canonical")
	}
}

func TestValidateChartDataBubbleLength(t *testing.T) {
	cd := ChartData{Type: ChartBubble, Series: []ChartSeries{{Name: "S", XValues: []float64{1}, Values: []float64{2}, BubbleSizes: []float64{1, 2}}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected bubble size length error")
	}
}

func TestBuildParseCombo(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}}}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, "<c:barChart>") || !strings.Contains(xml, "<c:lineChart>") {
		t.Fatalf("combo plots missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("combo chartSpace is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil {
		t.Fatalf("ParseChartSpace: %v", err)
	}
	if len(got.LineSeries) != 1 || got.LineSeries[0].Name != "line" || len(got.LineSeries[0].Values) != 3 {
		t.Fatalf("LineSeries = %+v", got.LineSeries)
	}
}

func TestValidateChartDataCombo(t *testing.T) {
	cd := baseChartData(ChartPie)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected non-bar combo rejection")
	}
}

func TestCanonicalComboRejects(t *testing.T) {
	ser := `<c:ser><c:idx val="0"/><c:order val="0"/><c:tx><c:v>s</c:v></c:tx><c:cat><c:strRef><c:strCache><c:pt idx="0"><c:v>a</c:v></c:pt></c:strCache></c:strRef></c:cat><c:val><c:numRef><c:numCache><c:pt idx="0"><c:v>1</c:v></c:pt></c:numCache></c:numRef></c:val></c:ser>`
	bar := `<c:barChart><c:barDir val="col"/><c:grouping val="clustered"/>` + ser + `<c:axId val="1"/><c:axId val="2"/></c:barChart>`
	line := `<c:lineChart><c:grouping val="standard"/>` + ser + `<c:axId val="1"/><c:axId val="2"/></c:lineChart>`
	axes := `<c:catAx><c:axId val="1"/></c:catAx><c:valAx><c:axId val="2"/></c:valAx>`
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"valid", `<c:chart><c:plotArea>` + bar + line + axes + `</c:plotArea></c:chart>`, true},
		{"two-bars", `<c:chart><c:plotArea>` + bar + bar + axes + `</c:plotArea></c:chart>`, true},
		{"bar-line-no-axid", `<c:chart><c:plotArea><c:barChart><c:barDir val="col"/><c:grouping val="clustered"/>` + ser + `<c:axId val="1"/><c:axId val="2"/></c:barChart><c:lineChart><c:grouping val="standard"/>` + ser + `</c:lineChart>` + axes + `</c:plotArea></c:chart>`, false},
		{"bad-line-child", `<c:chart><c:plotArea>` + bar + `<c:lineChart><c:grouping val="standard"/><c:bad/>` + ser + `<c:axId val="1"/><c:axId val="2"/></c:lineChart>` + axes + `</c:plotArea></c:chart>`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := xmlstore.Index([]byte(`<c:chartSpace xmlns:c="` + testChartNS + `">` + tc.body + `</c:chartSpace>`))
			if err != nil {
				t.Fatalf("Index: %v", err)
			}
			if got := IsCanonical(doc, doc.Root()); got != tc.want {
				t.Fatalf("IsCanonical = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestValidateChartDataComboLengths(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected combo length error")
	}
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, math.NaN()}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected combo NaN error")
	}
}

func TestBuildParseComboSecondaryAxis(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}}}
	cd.SecondaryAxis = true
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if strings.Count(xml, "<c:valAx>") != 2 || strings.Count(xml, "<c:catAx>") != 2 {
		t.Fatalf("secondary axes missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("secondary combo is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || !got.SecondaryAxis || len(got.LineSeries) != 1 {
		t.Fatalf("Parse = %+v, %v", got, err)
	}
}

func TestValidateChartDataSecondaryAxis(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.SecondaryAxis = true
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected SecondaryAxis without LineSeries rejection")
	}
}

func TestBuildParseComboArea(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}}}
	cd.AreaSeries = []ChartSeries{{Name: "area", Values: []float64{3, 2, 1}}}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, "<c:areaChart>") {
		t.Fatalf("area plot missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("bar+line+area is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || len(got.AreaSeries) != 1 || got.AreaSeries[0].Name != "area" {
		t.Fatalf("AreaSeries = %+v, %v", got.AreaSeries, err)
	}
}

func TestValidateChartDataArea(t *testing.T) {
	cd := baseChartData(ChartPie)
	cd.AreaSeries = []ChartSeries{{Name: "area", Values: []float64{1, 2, 3}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected non-bar area rejection")
	}
}

func TestValidateChartDataAreaLengths(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.AreaSeries = []ChartSeries{{Name: "area", Values: []float64{1}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected area length error")
	}
	cd.AreaSeries = []ChartSeries{{Name: "area", Values: []float64{1, 2, math.NaN()}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected area NaN error")
	}
}

func TestBarGroupingRoundTrip(t *testing.T) {
	for _, grouping := range []string{"stacked", "percentStacked"} {
		cd := baseChartData(ChartBar)
		cd.BarGrouping = grouping
		xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
		if err != nil {
			t.Fatalf("Build %s: %v", grouping, err)
		}
		if !strings.Contains(xml, `<c:grouping val="`+grouping+`"/>`) {
			t.Fatalf("grouping %s missing", grouping)
		}
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("Index: %v", err)
		}
		got, err := ParseChartSpace(doc, doc.Root())
		if err != nil || got.BarGrouping != grouping {
			t.Fatalf("Parse grouping = %q, %v", got.BarGrouping, err)
		}
	}
}

func TestValidateChartDataBarGrouping(t *testing.T) {
	cd := baseChartData(ChartPie)
	cd.BarGrouping = "stacked"
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected non-bar grouping rejection")
	}
	cd = baseChartData(ChartBar)
	cd.BarGrouping = "bad"
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected bad grouping rejection")
	}
}

func TestBuildParseAreaSecondaryAxis(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.AreaSeries = []ChartSeries{{Name: "area", Values: []float64{1, 2, 3}}}
	cd.AreaSecondaryAxis = true
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if strings.Count(xml, "<c:catAx>") != 2 || strings.Count(xml, "<c:valAx>") != 2 {
		t.Fatalf("secondary axes missing")
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("area secondary is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || !got.AreaSecondaryAxis || len(got.AreaSeries) != 1 {
		t.Fatalf("Parse = %+v, %v", got, err)
	}
}

func TestValidateChartDataAreaSecondaryAxis(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.AreaSecondaryAxis = true
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected area secondary without area rejection")
	}
}

func TestChartLegendRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendPosition = "b"
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, `<c:legendPos val="b"/>`) {
		t.Fatalf("legend missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("legend chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.LegendPosition != "b" {
		t.Fatalf("LegendPosition = %q, %v", got.LegendPosition, err)
	}
}

func TestValidateChartDataLegend(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendPosition = "bad"
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected bad legend position rejection")
	}
}

func TestChartLegendEntriesRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendPosition = "r"
	cd.LegendHiddenSeries = []int{1}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, `<c:legendEntry><c:idx val="1"/><c:delete val="1"/></c:legendEntry>`) {
		t.Fatalf("legendEntry missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("legend entries chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || len(got.LegendHiddenSeries) != 1 || got.LegendHiddenSeries[0] != 1 {
		t.Fatalf("LegendHiddenSeries = %+v, %v", got.LegendHiddenSeries, err)
	}
}

func TestValidateChartDataLegendEntry(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendHiddenSeries = []int{-1}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected negative legend index rejection")
	}
}

func TestChartLegendStyleRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendFontSize = 12
	cd.LegendOverlay = true
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, `defRPr sz="1200"`) || !strings.Contains(xml, `<c:overlay val="1"/>`) {
		t.Fatalf("legend style missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("legend style chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.LegendFontSize != 12 || !got.LegendOverlay {
		t.Fatalf("Parse = %+v, %v", got, err)
	}
}

func TestValidateChartDataLegendFontSize(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendFontSize = 401
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected legend font size rejection")
	}
}

func TestChartLegendFontFamilyRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendFontFamily = "Arial"
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, `<a:latin typeface="Arial"/>`) {
		t.Fatalf("legend font missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("legend font chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.LegendFontFamily != "Arial" {
		t.Fatalf("LegendFontFamily = %q, %v", got.LegendFontFamily, err)
	}
}

func TestChartAxisTitleRoundTrip(t *testing.T) {
	for _, typ := range []ChartType{ChartBar, ChartScatter, ChartBubble} {
		t.Run(typ.String(), func(t *testing.T) {
			cd := baseChartData(typ)
			cd.Axes = &ChartAxisOptions{CategoryTitle: "Q & A", ValueTitle: "Revenue <$>", TitleFontSize: 11, TitleFontFamily: "Arial", ValueTitleRotation: -90}
			xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
			if err != nil {
				t.Fatalf("BuildChartSpaceXML: %v", err)
			}
			if !strings.Contains(xml, "Q &amp; A") || !strings.Contains(xml, "Revenue &lt;$&gt;") {
				t.Fatalf("axis titles missing/unescaped: %s", xml)
			}
			if !strings.Contains(xml, `sz="1100"`) || !strings.Contains(xml, `<a:latin typeface="Arial"/>`) {
				t.Fatalf("axis title font missing: %s", xml)
			}
			if !strings.Contains(xml, `rot="-5400000"`) {
				t.Fatalf("axis title rotation missing: %s", xml)
			}
			doc, err := xmlstore.Index([]byte(xml))
			if err != nil {
				t.Fatalf("Index: %v", err)
			}
			if !IsCanonical(doc, doc.Root()) {
				t.Fatal("axis title chart is not canonical")
			}
			got, err := ParseChartSpace(doc, doc.Root())
			if err != nil || got.Axes == nil {
				t.Fatalf("ParseChartSpace axes = %+v, %v", got.Axes, err)
			}
			if got.Axes.CategoryTitle != "Q & A" || got.Axes.ValueTitle != "Revenue <$>" ||
				got.Axes.TitleFontSize != 11 || got.Axes.TitleFontFamily != "Arial" ||
				got.Axes.ValueTitleRotation != -90 {
				t.Fatalf("axis titles = %+v", got.Axes)
			}
		})
	}
}

func TestValidateAxisOptionsTitleInvalid(t *testing.T) {
	if err := ValidateAxisOptions(ChartAxisOptions{CategoryTitle: "bad\x00title"}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid axis title err = %v", err)
	}
	if err := ValidateAxisOptions(ChartAxisOptions{TitleFontSize: 401}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid title font size err = %v", err)
	}
	if err := ValidateAxisOptions(ChartAxisOptions{TitleFontFamily: "bad\x00"}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid title font family err = %v", err)
	}
	if err := ValidateAxisOptions(ChartAxisOptions{ValueTitleRotation: 91}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid title rotation err = %v", err)
	}
	if err := ValidateAxisOptions(ChartAxisOptions{CategoryTitleFontSize: 401}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid category title size err = %v", err)
	}
	if err := ValidateAxisOptions(ChartAxisOptions{ValueTitleFontFamily: "bad\x00"}, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid value title family err = %v", err)
	}
}

func TestBuildAxisTitleInvalid(t *testing.T) {
	bad := ChartAxisOptions{CategoryTitle: "bad\x00", ValueTitle: "bad\x00"}
	if _, err := BuildCatOrDateAxFragment(bad, 7, 8); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("cat title err = %v", err)
	}
	if _, err := BuildValAxFragment(bad, 7, 8); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("val title err = %v", err)
	}
}

func TestBuildAxisTitleFontOnlyAndInvalid(t *testing.T) {
	got, err := BuildValAxFragment(ChartAxisOptions{ValueTitle: "Revenue", TitleFontFamily: "Arial"}, 7, 8)
	if err != nil || !strings.Contains(got, `<a:latin typeface="Arial"/>`) || strings.Contains(got, `sz="`) {
		t.Fatalf("font-only title = %q, %v", got, err)
	}
	if _, err := BuildValAxFragment(ChartAxisOptions{ValueTitle: "Revenue", TitleFontFamily: "bad\x00"}, 7, 8); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("invalid font family err = %v", err)
	}
}

func TestChartLegendLayoutRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LegendLayout = &ChartLegendLayout{X: 0.65, Y: 0.05, Width: 0.3, Height: 0.2}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, `<c:xMode val="factor"/>`) || !strings.Contains(xml, `<c:x val="0.65"/>`) {
		t.Fatalf("legend layout missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("legend layout chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.LegendLayout == nil {
		t.Fatalf("LegendLayout = %+v, %v", got.LegendLayout, err)
	}
	if *got.LegendLayout != *cd.LegendLayout {
		t.Fatalf("LegendLayout = %+v, want %+v", *got.LegendLayout, *cd.LegendLayout)
	}
}

func TestValidateChartLegendLayout(t *testing.T) {
	for _, l := range []ChartLegendLayout{
		{X: -0.1, Width: 0.2, Height: 0.2},
		{X: 0, Width: 0, Height: 0.2},
		{X: 0, Width: 0.2, Height: 1.1},
	} {
		cd := baseChartData(ChartBar)
		cd.LegendLayout = &l
		if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("layout %+v err = %v", l, err)
		}
	}
}

func TestCanonicalLegendLayoutRejects(t *testing.T) {
	for _, raw := range []string{
		`<c:layout xmlns:c="` + nsChartML + `"/>`,
		`<c:layout xmlns:c="` + nsChartML + `"><c:manualLayout><c:xMode val="edge"/></c:manualLayout></c:layout>`,
		`<c:layout xmlns:c="` + nsChartML + `"><c:manualLayout><c:x><c:v/></c:x></c:manualLayout></c:layout>`,
	} {
		doc, err := xmlstore.Index([]byte(raw))
		if err != nil {
			t.Fatalf("Index: %v", err)
		}
		if CanonicalLegendLayout(doc, doc.Root()) {
			t.Fatalf("accepted invalid layout: %s", raw)
		}
	}
}

func TestParseAxisFloatMissing(t *testing.T) {
	raw := `<c:manualLayout xmlns:c="` + nsChartML + `"><c:y val="0.1"/></c:manualLayout>`
	doc, err := xmlstore.Index([]byte(raw))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if _, ok := parseAxisFloat(doc, doc.Root(), "x"); ok {
		t.Fatal("missing x parsed as present")
	}
}

func TestChartSecondaryTitleRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.SecondaryAxis = true
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{4, 4, 4}}}
	cd.Axes = &ChartAxisOptions{
		ValueTitle: "Primary", SecondaryValueTitle: "Rate",
		ValueTitleRotation: -90, SecondaryValueTitleRotation: -90,
	}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, ">Primary<") || !strings.Contains(xml, ">Rate<") {
		t.Fatalf("secondary title missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("secondary title chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.Axes == nil {
		t.Fatalf("Axes = %+v, %v", got.Axes, err)
	}
	if got.Axes.SecondaryValueTitle != "Rate" || got.Axes.SecondaryValueTitleRotation != -90 {
		t.Fatalf("secondary title = %+v", got.Axes)
	}
}

func TestValidateSecondaryTitleRequiresAxis(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Axes = &ChartAxisOptions{SecondaryValueTitle: "Rate"}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("secondary title without axis err = %v", err)
	}
}

func TestChartLegendBorderRoundTrip(t *testing.T) {
	for _, b := range []*ChartLegendBorder{
		{Width: 25400, Color: "FF0000"},
		{NoLine: true},
	} {
		cd := baseChartData(ChartBar)
		cd.LegendBorder = b
		xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
		if err != nil {
			t.Fatalf("BuildChartSpaceXML: %v", err)
		}
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("Index: %v", err)
		}
		if !IsCanonical(doc, doc.Root()) {
			t.Fatalf("legend border chart is not canonical: %s", xml)
		}
		got, err := ParseChartSpace(doc, doc.Root())
		if err != nil || got.LegendBorder == nil {
			t.Fatalf("LegendBorder = %+v, %v", got.LegendBorder, err)
		}
		if got.LegendBorder.NoLine != b.NoLine {
			t.Fatalf("NoLine = %v, want %v", got.LegendBorder.NoLine, b.NoLine)
		}
		if !b.NoLine && (got.LegendBorder.Color != b.Color || got.LegendBorder.Width != b.Width) {
			t.Fatalf("LegendBorder = %+v, want %+v", got.LegendBorder, b)
		}
	}
}

func TestValidateChartLegendBorderInvalid(t *testing.T) {
	for _, b := range []*ChartLegendBorder{
		{Color: "ZZZZZZ"},
		{Color: "FF00"},
		{Width: -1, Color: "000000"},
	} {
		cd := baseChartData(ChartBar)
		cd.LegendBorder = b
		if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("border %+v err = %v", b, err)
		}
	}
}

func TestChartLegendFillRoundTrip(t *testing.T) {
	cases := []struct {
		fill   *ChartLegendFill
		border *ChartLegendBorder
	}{
		{fill: &ChartLegendFill{Color: "FFFF00"}},
		{fill: &ChartLegendFill{NoFill: true}},
		{fill: &ChartLegendFill{Color: "FFFF00"}, border: &ChartLegendBorder{Width: 25400, Color: "FF0000"}},
	}
	for _, c := range cases {
		cd := baseChartData(ChartBar)
		cd.LegendFill, cd.LegendBorder = c.fill, c.border
		xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
		if err != nil {
			t.Fatalf("BuildChartSpaceXML: %v", err)
		}
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("Index: %v", err)
		}
		if !IsCanonical(doc, doc.Root()) {
			t.Fatalf("legend fill chart is not canonical: %s", xml)
		}
		got, err := ParseChartSpace(doc, doc.Root())
		if err != nil || got.LegendFill == nil {
			t.Fatalf("LegendFill = %+v, %v", got.LegendFill, err)
		}
		if got.LegendFill.NoFill != c.fill.NoFill || (!c.fill.NoFill && got.LegendFill.Color != c.fill.Color) {
			t.Fatalf("LegendFill = %+v, want %+v", got.LegendFill, c.fill)
		}
		if c.border != nil && (got.LegendBorder == nil || *got.LegendBorder != *c.border) {
			t.Fatalf("LegendBorder = %+v, want %+v", got.LegendBorder, c.border)
		}
	}
}

func TestValidateChartLegendFillInvalid(t *testing.T) {
	for _, c := range []string{"", "ZZZZZZ", "FF00"} {
		cd := baseChartData(ChartBar)
		cd.LegendFill = &ChartLegendFill{Color: c}
		if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("fill color %q err = %v", c, err)
		}
	}
}

func TestChartAxisTitlePerAxisStyles(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.SecondaryAxis = true
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{4, 4, 4}}}
	cd.Axes = &ChartAxisOptions{
		TitleFontSize: 11, TitleFontFamily: "Arial",
		CategoryTitle: "Q", CategoryTitleFontSize: 10, CategoryTitleFontFamily: "Times New Roman",
		ValueTitle: "V", ValueTitleFontSize: 12, ValueTitleFontFamily: "Courier New",
		SecondaryValueTitle: "S", SecondaryValueTitleFontSize: 9, SecondaryValueTitleFontFamily: "Verdana",
	}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	for _, want := range []string{`sz="1000"`, `sz="1200"`, `sz="900"`, `typeface="Times New Roman"`, `typeface="Courier New"`, `typeface="Verdana"`} {
		if !strings.Contains(xml, want) {
			t.Fatalf("missing %s: %s", want, xml)
		}
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("per-axis title chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.Axes == nil {
		t.Fatalf("Axes = %+v, %v", got.Axes, err)
	}
	if got.Axes.CategoryTitleFontSize != 10 || got.Axes.CategoryTitleFontFamily != "Times New Roman" ||
		got.Axes.ValueTitleFontSize != 12 || got.Axes.ValueTitleFontFamily != "Courier New" ||
		got.Axes.SecondaryValueTitleFontSize != 9 || got.Axes.SecondaryValueTitleFontFamily != "Verdana" {
		t.Fatalf("per-axis styles = %+v", got.Axes)
	}
}

func TestChartAxisTitleRunsRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Axes = &ChartAxisOptions{CategoryTitleRuns: []ChartTitleRun{
		{Text: "Q", Bold: true, Size: 10, FontFamily: "Arial", Color: "0070C0"},
		{Text: "1", Underline: "sng", Strike: "sngStrike", SchemeColor: "accent1"},
	}}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	for _, want := range []string{`b="1"`, `sz="1000"`, `typeface="Arial"`, `srgbClr val="0070C0"`, `u="sng"`, `strike="sngStrike"`, `schemeClr val="accent1"`, `<a:t>Q</a:t>`, `<a:t>1</a:t>`} {
		if !strings.Contains(xml, want) {
			t.Fatalf("missing %s: %s", want, xml)
		}
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("rich axis title chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.Axes == nil {
		t.Fatalf("Axes = %+v, %v", got.Axes, err)
	}
	runs := got.Axes.CategoryTitleRuns
	if len(runs) != 2 || runs[0].Text != "Q" || !runs[0].Bold || runs[0].Size != 10 ||
		runs[0].FontFamily != "Arial" || runs[0].Color != "0070C0" || runs[1].Text != "1" ||
		runs[1].Underline != "sng" || runs[1].Strike != "sngStrike" || runs[1].SchemeColor != "accent1" {
		t.Fatalf("runs = %+v", runs)
	}
}

func TestValidateChartTitleRunsInvalid(t *testing.T) {
	for _, r := range []ChartTitleRun{
		{Text: "x", Size: 401},
		{Text: "x", Color: "ZZZZZZ"},
		{Text: "bad\x00"},
		{Text: "x", Underline: "wavy"},
		{Text: "x", Strike: "bad"},
		{Text: "x", SchemeColor: "nope"},
		{Text: "x", Color: "FF0000", SchemeColor: "accent1"},
	} {
		a := ChartAxisOptions{ValueTitleRuns: []ChartTitleRun{r}}
		if err := ValidateAxisOptions(a, "op"); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("run %+v err = %v", r, err)
		}
	}
}

func TestChartLineSecondarySeriesRoundTrip(t *testing.T) {
	cd := baseChartData(ChartLine)
	cd.SecondaryLineSeries = []ChartSeries{{Name: "right", Values: []float64{40, 44, 41}}}
	cd.Axes = &ChartAxisOptions{ValueTitle: "Left", SecondaryValueTitle: "Right", SecondaryValueTitleRotation: -90}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if strings.Count(xml, "<c:lineChart>") != 2 || !strings.Contains(xml, ">Right<") {
		t.Fatalf("secondary line chart missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("line secondary chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || len(got.SecondaryLineSeries) != 1 || !got.SecondaryAxis {
		t.Fatalf("SecondaryLineSeries = %+v/%v, %v", got.SecondaryLineSeries, got.SecondaryAxis, err)
	}
	if got.SecondaryLineSeries[0].Name != "right" || len(got.SecondaryLineSeries[0].Values) != 3 {
		t.Fatalf("secondary series = %+v", got.SecondaryLineSeries[0])
	}
	if got.Axes == nil || got.Axes.SecondaryValueTitle != "Right" {
		t.Fatalf("secondary title = %+v", got.Axes)
	}
}

func TestValidateSecondaryLineSeries(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.SecondaryLineSeries = []ChartSeries{{Name: "x", Values: []float64{1, 2, 3}}}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bar secondary line err = %v", err)
	}
	cd = baseChartData(ChartLine)
	cd.SecondaryLineSeries = []ChartSeries{{Name: "x", Values: []float64{1, 2}}}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("length mismatch err = %v", err)
	}
	cd = baseChartData(ChartLine)
	cd.SecondaryLineSeries = []ChartSeries{{Name: "x", Values: []float64{math.NaN(), 2, 3}}}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("nan err = %v", err)
	}
}

func TestChartBarSecondarySeriesRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.SecondaryBarSeries = []ChartSeries{{Name: "right", Values: []float64{40, 44, 41}}}
	cd.Axes = &ChartAxisOptions{ValueTitle: "Left", SecondaryValueTitle: "Right", SecondaryValueTitleRotation: -90}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if strings.Count(xml, "<c:barChart>") != 2 || !strings.Contains(xml, ">Right<") {
		t.Fatalf("secondary bar chart missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("bar secondary chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || len(got.SecondaryBarSeries) != 1 {
		t.Fatalf("SecondaryBarSeries = %+v, %v", got.SecondaryBarSeries, err)
	}
	if got.SecondaryBarSeries[0].Name != "right" || len(got.SecondaryBarSeries[0].Values) != 3 {
		t.Fatalf("secondary series = %+v", got.SecondaryBarSeries[0])
	}
	if got.Axes == nil || got.Axes.SecondaryValueTitle != "Right" {
		t.Fatalf("secondary title = %+v", got.Axes)
	}
}

func TestValidateSecondaryBarSeries(t *testing.T) {
	cd := baseChartData(ChartLine)
	cd.SecondaryBarSeries = []ChartSeries{{Name: "x", Values: []float64{1, 2, 3}}}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("line secondary bar err = %v", err)
	}
	cd = baseChartData(ChartBar)
	cd.SecondaryBarSeries = []ChartSeries{{Name: "x", Values: []float64{1, 2, 3}}}
	cd.LineSeries = []ChartSeries{{Name: "l", Values: []float64{1, 2, 3}}}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bar+bar+line err = %v", err)
	}
	cd = baseChartData(ChartBar)
	cd.SecondaryBarSeries = []ChartSeries{{Name: "x", Values: []float64{math.NaN(), 2, 3}}}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("bar secondary nan err = %v", err)
	}
}

func TestChartSecondaryCategoryTitleRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.SecondaryBarSeries = []ChartSeries{{Name: "right", Values: []float64{40, 44, 41}}}
	cd.Axes = &ChartAxisOptions{SecondaryCategoryTitle: "Right Cat", SecondaryCategoryTitleRotation: 0}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, ">Right Cat<") || strings.Count(xml, `<c:delete val="0"/>`) != 4 {
		t.Fatalf("secondary category title missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("secondary category title chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.Axes == nil || got.Axes.SecondaryCategoryTitle != "Right Cat" {
		t.Fatalf("Axes = %+v, %v", got.Axes, err)
	}
}

func TestValidateSecondaryCategoryTitleRequiresAxis(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Axes = &ChartAxisOptions{SecondaryCategoryTitle: "Right Cat"}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("secondary category title without axis err = %v", err)
	}
}

func TestChartTitleRunsRoundTrip(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Title = ""
	cd.TitleRuns = []ChartTitleRun{
		{Text: "Rich", Bold: true, Color: "0070C0"},
		{Text: " Title", Underline: "sng"},
	}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, `<a:t>Rich</a:t>`) || !strings.Contains(xml, `<a:t> Title</a:t>`) {
		t.Fatalf("title runs missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("title runs chart is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || len(got.TitleRuns) != 2 {
		t.Fatalf("TitleRuns = %+v, %v", got.TitleRuns, err)
	}
	if got.Title != "Rich Title" || !got.TitleRuns[0].Bold || got.TitleRuns[1].Underline != "sng" {
		t.Fatalf("title/runs = %q/%+v", got.Title, got.TitleRuns)
	}
}

func TestValidateChartTitleDocRunsInvalid(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.TitleRuns = []ChartTitleRun{{Text: "x", Color: "bad"}}
	if err := ValidateChartData(cd, "op"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("title run err = %v", err)
	}
}

func TestBuildParseAreaLineCombo(t *testing.T) {
	cd := baseChartData(ChartArea)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{4, 4, 4}, DataLabel: &ChartDataLabel{Show: true, Position: "ctr"}}}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if !strings.Contains(xml, "<c:areaChart>") || !strings.Contains(xml, "<c:lineChart>") {
		t.Fatalf("area+line plots missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("area+line is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || len(got.LineSeries) != 1 || got.LineSeries[0].Name != "line" || got.SecondaryAxis {
		t.Fatalf("Parse = %+v, %v", got, err)
	}
}

func TestBuildParseAreaLineSecondary(t *testing.T) {
	cd := baseChartData(ChartArea)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{40, 44, 41}}}
	cd.SecondaryAxis = true
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if strings.Count(xml, "<c:catAx>") != 2 || strings.Count(xml, "<c:valAx>") != 2 {
		t.Fatalf("secondary axes missing: %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("area+line secondary is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || !got.SecondaryAxis || len(got.LineSeries) != 1 {
		t.Fatalf("Parse = %+v, %v", got, err)
	}
}

func TestValidateChartDataAreaLine(t *testing.T) {
	cd := baseChartData(ChartArea)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}}}
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("area+line validation: %v", err)
	}
	cd.SecondaryAxis = true
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("area+line secondary validation: %v", err)
	}
	cd = baseChartData(ChartPie)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}}}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected non-area/bar LineSeries rejection")
	}
}

func TestBuildParseSeriesDataLabels(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Series[0].DataLabel = &ChartDataLabel{Show: true, Position: "ctr"}
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{4, 4, 4}, DataLabel: &ChartDataLabel{Show: true, Position: "ctr"}}}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("BuildChartSpaceXML: %v", err)
	}
	if strings.Count(xml, "<c:dLbls>") != 2 {
		t.Fatalf("dLbls count = %d: %s", strings.Count(xml, "<c:dLbls>"), xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Series[0].DataLabel == nil || got.Series[0].DataLabel.Position != "ctr" {
		t.Fatalf("series label = %+v", got.Series[0].DataLabel)
	}
	if len(got.LineSeries) != 1 || got.LineSeries[0].DataLabel == nil || got.LineSeries[0].DataLabel.Position != "ctr" {
		t.Fatalf("line label = %+v", got.LineSeries)
	}
}

func TestValidateSeriesDataLabelPosition(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Series[0].DataLabel = &ChartDataLabel{Show: true, Position: "middle"}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected invalid series data label position")
	}
	cd = baseChartData(ChartLine)
	cd.Series[0].DataLabel = &ChartDataLabel{Show: true, Position: "ctr"}
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("line series label: %v", err)
	}
	cd = baseChartData(ChartBar)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}, DataLabel: &ChartDataLabel{Show: true, Position: "ctr"}}}
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("line overlay label: %v", err)
	}
	cd = baseChartData(ChartBar)
	cd.AreaSeries = []ChartSeries{{Name: "area", Values: []float64{1, 2, 3}, DataLabel: &ChartDataLabel{Show: true}}}
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("area overlay empty label: %v", err)
	}
	cd.AreaSeries[0].DataLabel.Position = "ctr"
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected area overlay ctr label rejection")
	}
}

func TestSeriesDataLabelAllowedTypes(t *testing.T) {
	for _, tc := range []struct {
		typ ChartType
		pos string
	}{
		{ChartBar, "ctr"}, {ChartLine, "ctr"},
		{ChartArea, ""}, {ChartPie, ""}, {ChartDoughnut, ""}, {ChartRadar, ""}, {ChartBar3D, ""},
	} {
		cd := baseChartData(tc.typ)
		cd.Series[0].DataLabel = &ChartDataLabel{Show: true, Position: tc.pos}
		if err := ValidateChartData(cd, "test"); err != nil {
			t.Errorf("%v series label: %v", tc.typ, err)
			continue
		}
		xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
		if err != nil {
			t.Errorf("%v build: %v", tc.typ, err)
			continue
		}
		if !strings.Contains(xml, "<c:dLbls>") {
			t.Errorf("%v label missing", tc.typ)
		}
	}
	cd := baseChartData(ChartBar)
	cd.Series[0].DataLabel = &ChartDataLabel{Show: true, Position: "t"}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected non-ctr series label rejection")
	}
}

func TestSeriesDataLabelSecondaryBranches(t *testing.T) {
	cd := baseChartData(ChartLine)
	cd.SecondaryLineSeries = []ChartSeries{{Name: "right", Values: []float64{1, 2, 3}, DataLabel: &ChartDataLabel{Show: true, Position: "ctr"}}}
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("secondary line label: %v", err)
	}
	cd = baseChartData(ChartBar)
	cd.SecondaryBarSeries = []ChartSeries{{Name: "right", Values: []float64{1, 2, 3}, DataLabel: &ChartDataLabel{Show: true, Position: "ctr"}}}
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("secondary bar ctr label: %v", err)
	}
	cd.SecondaryBarSeries[0].DataLabel.Position = "t"
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected secondary bar t label rejection")
	}
	cd = baseChartData(ChartScatter)
	cd.Series[0].DataLabel = &ChartDataLabel{Show: true}
	if err := ValidateChartData(cd, "test"); err == nil {
		t.Fatal("expected scatter label rejection")
	}
}

func TestBuildParseSeriesStyle(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Series[0].Style = &ChartSeriesStyle{
		Fill: ChartColor{RGB: "FF0000"}, Line: ChartColor{Scheme: "accent1"}, LineWidth: 12700,
	}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, want := range []string{`<c:spPr><a:solidFill><a:srgbClr val="FF0000"/></a:solidFill><a:ln w="12700"><a:solidFill><a:schemeClr val="accent1"/></a:solidFill></a:ln></c:spPr>`} {
		if !strings.Contains(xml, want) {
			t.Fatalf("style XML missing %q: %s", want, xml)
		}
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("series style is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Series[0].Style == nil || got.Series[0].Style.Fill.RGB != "FF0000" ||
		got.Series[0].Style.Line.Scheme != "accent1" || got.Series[0].Style.LineWidth != 12700 {
		t.Fatalf("style = %+v", got.Series[0].Style)
	}
}

func TestValidateSeriesStyle(t *testing.T) {
	base := baseChartData(ChartBar)
	cases := []ChartSeriesStyle{
		{LineWidth: -1},
		{Fill: ChartColor{RGB: "FF0000", Scheme: "accent1"}},
		{Fill: ChartColor{RGB: "BAD"}},
		{Fill: ChartColor{Scheme: "nope"}},
	}
	for _, st := range cases {
		cd := base
		cd.Series[0].Style = &st
		if err := ValidateChartData(cd, "test"); err == nil {
			t.Fatalf("expected style rejection: %+v", st)
		}
	}
}

func TestSeriesStyleBranches(t *testing.T) {
	base := baseChartData(ChartBar)
	for _, st := range []ChartSeriesStyle{
		{},
		{Fill: ChartColor{RGB: "00FF00"}},
		{Line: ChartColor{Scheme: "accent2"}},
		{LineWidth: 12700},
	} {
		cd := base
		cd.Series[0].Style = &st
		if err := ValidateChartData(cd, "test"); err != nil {
			t.Fatalf("valid style %+v: %v", st, err)
		}
		xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
		if err != nil {
			t.Fatalf("build style %+v: %v", st, err)
		}
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("index style %+v: %v", st, err)
		}
		if !IsCanonical(doc, doc.Root()) {
			t.Fatalf("style %+v not canonical: %s", st, xml)
		}
		got, err := ParseChartSpace(doc, doc.Root())
		if err != nil {
			t.Fatalf("parse style %+v: %v", st, err)
		}
		if st == (ChartSeriesStyle{}) {
			if got.Series[0].Style != nil {
				t.Fatalf("empty style parsed as %+v", got.Series[0].Style)
			}
		} else if got.Series[0].Style == nil {
			t.Fatalf("style %+v not parsed", st)
		}
	}
	if _, err := chartColorXML(ChartColor{}); err == nil {
		t.Fatal("expected empty chart color error")
	}
	if _, err := chartSeriesStyleXML(ChartSeriesStyle{}); err != nil {
		t.Fatalf("empty style build: %v", err)
	}
}

func TestCanonicalSeriesSpPrRejects(t *testing.T) {
	cases := []string{
		`<c:spPr/>`,
		`<c:spPr><a:noFill/></c:spPr>`,
		`<c:spPr><a:solidFill/></c:spPr>`,
		`<c:spPr><a:ln><a:noFill/></a:ln></c:spPr>`,
		`<c:spPr><a:ln><a:solidFill><a:srgbClr val="XYZ"/></a:solidFill></a:ln></c:spPr>`,
	}
	for _, frag := range cases {
		cd := baseChartData(ChartBar)
		xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
		if err != nil {
			t.Fatalf("base build: %v", err)
		}
		xml = strings.Replace(xml, `<c:tx><c:strRef><c:f>Sheet1!$B$1</c:f>`, `<c:tx><c:strRef><c:f>Sheet1!$B$1</c:f>`, 1)
		xml = strings.Replace(xml, `</c:tx>`, `</c:tx>`+frag, 1)
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("index: %v", err)
		}
		if IsCanonical(doc, doc.Root()) {
			t.Fatalf("fragment should be non-canonical: %s", frag)
		}
	}
}

func TestSeriesStyleOverlays(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.LineSeries = []ChartSeries{{Name: "line", Values: []float64{1, 2, 3}, Style: &ChartSeriesStyle{Line: ChartColor{Scheme: "accent2"}, LineWidth: 25400}}}
	cd.AreaSeries = []ChartSeries{{Name: "area", Values: []float64{3, 2, 1}, Style: &ChartSeriesStyle{Fill: ChartColor{RGB: "00FF00"}}}}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("overlay styles not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.LineSeries[0].Style == nil || got.LineSeries[0].Style.Line.Scheme != "accent2" {
		t.Fatalf("line style = %+v", got.LineSeries[0].Style)
	}
	if got.AreaSeries[0].Style == nil || got.AreaSeries[0].Style.Fill.RGB != "00FF00" {
		t.Fatalf("area style = %+v", got.AreaSeries[0].Style)
	}
	cd = baseChartData(ChartBar)
	cd.SecondaryBarSeries = []ChartSeries{{Name: "bar2", Values: []float64{4, 5, 6}, Style: &ChartSeriesStyle{Fill: ChartColor{Scheme: "accent1"}}}}
	xml, err = BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build bar2: %v", err)
	}
	doc, _ = xmlstore.Index([]byte(xml))
	got, err = ParseChartSpace(doc, doc.Root())
	if err != nil || got.SecondaryBarSeries[0].Style == nil || got.SecondaryBarSeries[0].Style.Fill.Scheme != "accent1" {
		t.Fatalf("bar2 style = %+v, %v", got.SecondaryBarSeries, err)
	}

	cd = baseChartData(ChartLine)
	cd.SecondaryLineSeries = []ChartSeries{{Name: "right", Values: []float64{1, 2, 3}, Style: &ChartSeriesStyle{Line: ChartColor{RGB: "FF0000"}}}}
	xml, err = BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build line: %v", err)
	}
	doc, _ = xmlstore.Index([]byte(xml))
	got, err = ParseChartSpace(doc, doc.Root())
	if err != nil || got.SecondaryLineSeries[0].Style == nil || got.SecondaryLineSeries[0].Style.Line.RGB != "FF0000" {
		t.Fatalf("secondary line style = %+v, %v", got.SecondaryLineSeries, err)
	}
}

func TestCanonicalSeriesSpPrDirect(t *testing.T) {
	cases := []struct {
		frag string
		want bool
	}{
		{`<c:spPr><a:solidFill><a:srgbClr val="FF0000"/></a:solidFill></c:spPr>`, true},
		{`<c:spPr><a:solidFill><a:schemeClr val="accent1"/></a:solidFill></c:spPr>`, true},
		{`<c:spPr><a:ln><a:solidFill><a:schemeClr val="accent2"/></a:solidFill></a:ln></c:spPr>`, true},
		{`<c:spPr><a:ln w="12700"/></c:spPr>`, true},
		{`<c:spPr/>`, false},
		{`<c:spPr><a:noFill/></c:spPr>`, false},
		{`<c:spPr><a:solidFill/></c:spPr>`, false},
		{`<c:spPr><a:solidFill><a:schemeClr val="nope"/></a:solidFill></c:spPr>`, false},
		{`<c:spPr><a:ln><a:solidFill><a:srgbClr val="FF0000"/></a:solidFill><a:noFill/></a:ln></c:spPr>`, false},
	}
	for _, tc := range cases {
		xml := strings.Replace(tc.frag, "<c:spPr>", `<c:spPr xmlns:c="`+nsChartML+`" xmlns:a="`+nsDrawingML+`">`, 1)
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("index: %v", err)
		}
		if got := canonicalSeriesSpPr(doc, doc.Root()); got != tc.want {
			t.Errorf("canonicalSeriesSpPr(%s) = %v, want %v", tc.frag, got, tc.want)
		}
	}
}

func TestBuildParseSeriesMarker(t *testing.T) {
	cd := baseChartData(ChartLine)
	cd.Series[0].Marker = &ChartMarker{Symbol: "diamond", Size: 9, Fill: ChartColor{RGB: "FF0000"}, Line: ChartColor{Scheme: "accent2"}, LineWidth: 12700}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !strings.Contains(xml, `<c:marker><c:symbol val="diamond"/><c:size val="9"/><c:spPr>`) {
		t.Fatalf("marker XML = %s", xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("marker is not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	m := got.Series[0].Marker
	if m == nil || m.Symbol != "diamond" || m.Size != 9 || m.Fill.RGB != "FF0000" || m.Line.Scheme != "accent2" || m.LineWidth != 12700 {
		t.Fatalf("marker = %+v", m)
	}
}

func TestValidateSeriesMarker(t *testing.T) {
	base := baseChartData(ChartLine)
	for _, m := range []*ChartMarker{
		{Symbol: "nope"},
		{Size: 1},
		{Size: 73},
		{LineWidth: -1},
		{Fill: ChartColor{RGB: "BAD"}},
		{Line: ChartColor{Scheme: "nope"}},
	} {
		cd := base
		cd.Series[0].Marker = m
		if err := ValidateChartData(cd, "test"); err == nil {
			t.Fatalf("expected marker rejection: %+v", m)
		}
	}
	cd := base
	cd.Series[0].Marker = &ChartMarker{Symbol: "none"}
	if err := ValidateChartData(cd, "test"); err != nil {
		t.Fatalf("marker none: %v", err)
	}
}

func TestChartMarkerBranches(t *testing.T) {
	frag, err := chartMarkerXML(ChartMarker{})
	if err != nil || frag != `<c:marker><c:symbol val="circle"/></c:marker>` {
		t.Fatalf("empty marker = %q, %v", frag, err)
	}
	frag, err = chartMarkerXML(ChartMarker{Symbol: "none", Size: 2, LineWidth: 12700})
	if err != nil || !strings.Contains(frag, `<c:symbol val="none"/>`) || !strings.Contains(frag, `<c:size val="2"/>`) {
		t.Fatalf("sized marker = %q, %v", frag, err)
	}
}

func TestCanonicalSeriesMarkerDirect(t *testing.T) {
	cases := []struct {
		frag string
		want bool
	}{
		{`<c:marker><c:symbol val="circle"/></c:marker>`, true},
		{`<c:marker><c:size val="8"/></c:marker>`, true},
		{`<c:marker><c:spPr><a:solidFill><a:srgbClr val="FF0000"/></a:solidFill></c:spPr></c:marker>`, true},
		{`<c:marker/>`, false},
		{`<c:marker><c:symbol val="nope"/></c:marker>`, false},
		{`<c:marker><c:size val="1"/></c:marker>`, false},
		{`<c:marker><c:size val="73"/></c:marker>`, false},
		{`<c:marker><c:symbol val="circle"/><c:symbol val="square"/></c:marker>`, false},
		{`<c:marker><c:spPr/></c:marker>`, false},
		{`<c:marker><c:nope/></c:marker>`, false},
	}
	for _, tc := range cases {
		xml := strings.Replace(tc.frag, "<c:marker>", `<c:marker xmlns:c="`+nsChartML+`" xmlns:a="`+nsDrawingML+`">`, 1)
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("index: %v", err)
		}
		if got := canonicalSeriesMarker(doc, doc.Root()); got != tc.want {
			t.Errorf("canonicalSeriesMarker(%s) = %v, want %v", tc.frag, got, tc.want)
		}
	}
}

func TestBuildParseGridlines(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Axes = &ChartAxisOptions{
		ValueMajorGridlines:    &ChartGridlines{Line: ChartColor{RGB: "FF0000"}, Width: 12700},
		ValueMinorGridlines:    &ChartGridlines{NoLine: true},
		CategoryMajorGridlines: &ChartGridlines{Line: ChartColor{Scheme: "accent1"}},
		CategoryMinorGridlines: &ChartGridlines{},
	}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, want := range []string{"<c:majorGridlines>", "<c:minorGridlines>", `<a:noFill/>`, `<a:schemeClr val="accent1"/>`} {
		if !strings.Contains(xml, want) {
			t.Fatalf("gridlines missing %q: %s", want, xml)
		}
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("gridlines not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.Axes == nil {
		t.Fatalf("Parse = %+v, %v", got.Axes, err)
	}
	if got.Axes.ValueMajorGridlines == nil || got.Axes.ValueMajorGridlines.Line.RGB != "FF0000" || got.Axes.ValueMajorGridlines.Width != 12700 {
		t.Fatalf("value major = %+v", got.Axes.ValueMajorGridlines)
	}
	if got.Axes.ValueMinorGridlines == nil || !got.Axes.ValueMinorGridlines.NoLine {
		t.Fatalf("value minor = %+v", got.Axes.ValueMinorGridlines)
	}
	if got.Axes.CategoryMajorGridlines == nil || got.Axes.CategoryMajorGridlines.Line.Scheme != "accent1" {
		t.Fatalf("cat major = %+v", got.Axes.CategoryMajorGridlines)
	}
	if got.Axes.CategoryMinorGridlines == nil {
		t.Fatal("cat minor missing")
	}
}

func TestValidateGridlines(t *testing.T) {
	for _, g := range []*ChartGridlines{{Width: -1}, {Line: ChartColor{RGB: "BAD"}}, {Line: ChartColor{RGB: "FF0000", Scheme: "accent1"}}} {
		cd := baseChartData(ChartBar)
		cd.Axes = &ChartAxisOptions{ValueMajorGridlines: g}
		if err := ValidateChartData(cd, "test"); err == nil {
			t.Fatalf("expected gridlines rejection: %+v", g)
		}
	}
}

func TestGridlinesBranches(t *testing.T) {
	for _, g := range []*ChartGridlines{nil, {}, {NoLine: true}, {Line: ChartColor{RGB: "FF0000"}, Width: 12700}} {
		cd := baseChartData(ChartBar)
		cd.Axes = &ChartAxisOptions{ValueMajorGridlines: g}
		if err := ValidateChartData(cd, "test"); err != nil {
			t.Fatalf("valid gridlines %+v: %v", g, err)
		}
	}
	cases := []struct {
		frag string
		want bool
	}{
		{`<c:majorGridlines/>`, true},
		{`<c:majorGridlines><c:spPr><a:ln><a:noFill/></a:ln></c:spPr></c:majorGridlines>`, true},
		{`<c:majorGridlines><c:spPr><a:ln><a:solidFill><a:srgbClr val="FF0000"/></a:solidFill></a:ln></c:spPr></c:majorGridlines>`, true},
		{`<c:majorGridlines><c:spPr/></c:majorGridlines>`, false},
		{`<c:majorGridlines><c:spPr><a:ln><a:solidFill><a:srgbClr val="BAD"/></a:solidFill></a:ln></c:spPr></c:majorGridlines>`, false},
		{`<c:majorGridlines><c:spPr><a:ln/></c:spPr><c:spPr/></c:majorGridlines>`, false},
		{`<c:majorGridlines><c:nope/></c:majorGridlines>`, false},
	}
	for _, tc := range cases {
		xml := strings.Replace(tc.frag, "<c:majorGridlines>", `<c:majorGridlines xmlns:c="`+nsChartML+`" xmlns:a="`+nsDrawingML+`">`, 1)
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("index: %v", err)
		}
		if got := canonicalGridlines(doc, doc.Root()); got != tc.want {
			t.Errorf("canonicalGridlines(%s) = %v, want %v", tc.frag, got, tc.want)
		}
	}
}

func TestBuildParseAxisNumberFormats(t *testing.T) {
	cd := baseChartData(ChartBar)
	cd.Axes = &ChartAxisOptions{ValueNumberFormat: "#,##0.0", CategoryNumberFormat: "0.0%"}
	xml, err := BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if strings.Count(xml, `<c:numFmt formatCode=`) != 2 {
		t.Fatalf("numFmt count = %d: %s", strings.Count(xml, `<c:numFmt formatCode=`), xml)
	}
	doc, err := xmlstore.Index([]byte(xml))
	if err != nil {
		t.Fatalf("Index: %v", err)
	}
	if !IsCanonical(doc, doc.Root()) {
		t.Fatal("numFmt not canonical")
	}
	got, err := ParseChartSpace(doc, doc.Root())
	if err != nil || got.Axes == nil || got.Axes.ValueNumberFormat != "#,##0.0" || got.Axes.CategoryNumberFormat != "0.0%" {
		t.Fatalf("axes = %+v, %v", got.Axes, err)
	}

	cd = baseChartData(ChartLine)
	cd.SecondaryLineSeries = []ChartSeries{{Name: "right", Values: []float64{1, 2, 3}}}
	cd.Axes = &ChartAxisOptions{ValueNumberFormat: "0", SecondaryValueNumberFormat: "0.0%"}
	xml, err = BuildChartSpaceXML(cd, testSheetName, testCatAxID, testValAxID)
	if err != nil {
		t.Fatalf("Build secondary: %v", err)
	}
	doc, _ = xmlstore.Index([]byte(xml))
	got, err = ParseChartSpace(doc, doc.Root())
	if err != nil || got.Axes == nil || got.Axes.SecondaryValueNumberFormat != "0.0%" {
		t.Fatalf("secondary fmt = %+v, %v", got.Axes, err)
	}
}

func TestValidateAxisNumberFormat(t *testing.T) {
	for _, f := range []string{"bad\x00fmt", strings.Repeat("0", 256)} {
		cd := baseChartData(ChartBar)
		cd.Axes = &ChartAxisOptions{ValueNumberFormat: f}
		if err := ValidateChartData(cd, "test"); err == nil {
			t.Fatalf("expected format rejection %q", f)
		}
	}
}

func TestChartNumFmtBranches(t *testing.T) {
	if frag, err := chartNumFmtXML(""); err != nil || frag != "" {
		t.Fatalf("empty numFmt = %q, %v", frag, err)
	}
	if _, err := chartNumFmtXML("bad\x00"); err == nil {
		t.Fatal("expected control-char numFmt error")
	}
	cases := []struct {
		frag string
		want bool
	}{
		{`<c:valAx><c:numFmt formatCode="0.0%"/></c:valAx>`, true},
		{`<c:valAx><c:numFmt/></c:valAx>`, false},
		{`<c:valAx><c:numFmt formatCode="0"><c:nope/></c:numFmt></c:valAx>`, false},
	}
	for _, tc := range cases {
		xml := strings.Replace(tc.frag, "<c:valAx>", `<c:valAx xmlns:c="`+nsChartML+`" xmlns:a="`+nsDrawingML+`">`, 1)
		doc, err := xmlstore.Index([]byte(xml))
		if err != nil {
			t.Fatalf("index: %v", err)
		}
		if got := CanonicalAxExtensions(doc, doc.Root(), true); got != tc.want {
			t.Errorf("CanonicalAxExtensions(%s) = %v, want %v", tc.frag, got, tc.want)
		}
	}
	if _, err := BuildValAxFragment(ChartAxisOptions{ValueNumberFormat: "bad\x00"}, 1, 2); err == nil {
		t.Fatal("expected valAx numFmt build error")
	}
	if _, err := BuildCatOrDateAxFragment(ChartAxisOptions{CategoryNumberFormat: "bad\x00"}, 1, 2); err == nil {
		t.Fatal("expected catAx numFmt build error")
	}
}
