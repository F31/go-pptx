package chart

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/ooxmlns"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// 命名空间常量（与根包 template.go 同步）。const 不能跨包 alias，必须
// 在 internal/chart 内部维护一份。修改根包常量值时务必同步此处；任何
// 不一致都会破坏 chart Part 字面输出（B1 黄金语料哈希 regression）。
const (
	nsChartML        = ooxmlns.ChartML
	nsDrawingML      = ooxmlns.DrawingML
	nsOfficeDocument = ooxmlns.OfficeDocument
)

// BuildChartSpaceXML 生成规范布局的 c:chartSpace（受限三类）。
//
// 参数：
//   - sheetName：图表引用对应工作表名（默认 "Sheet1"；与 ChartSpec / Workbook 共享）；
//   - catAxID / valAxID：图表组内部作用域的轴 ID（与 ChartAxisOptions 引用配套）。
//
// 错误一律包为 *BuildError，根包 wrapper 负责转换为 *pptx.OperationError。
// ADR-017 第三批：实现从根包 chart.go 搬入；调用方零修改（wrapper 保持同名）。
func BuildChartSpaceXML(cd ChartData, sheetName string, catAxID, valAxID int) (string, error) {
	esc := func(s string) (string, error) { return xmlstore.EscapeText(s) }
	n := len(cd.Categories)
	if (cd.Type == ChartScatter || cd.Type == ChartBubble) && len(cd.Series) > 0 {
		n = len(cd.Series[0].XValues)
	}
	lastRow := n + 1
	catRef := sheetName + `!$A$2:$A$` + strconv.Itoa(lastRow)

	var sb strings.Builder
	sb.WriteString(`<c:chartSpace xmlns:c="` + nsChartML + `" xmlns:a="` + nsDrawingML +
		`" xmlns:r="` + nsOfficeDocument + `">`)
	sb.WriteString(`<c:chart>`)
	if cd.Title != "" {
		t, err := esc(cd.Title)
		if err != nil {
			return "", &BuildError{Op: "chart", Message: "title: " + err.Error(), Sentinel: ErrInvalidArgument}
		}
		sb.WriteString(`<c:title><c:tx><c:rich><a:bodyPr/><a:lstStyle/><a:p><a:r>` +
			`<a:rPr lang="en-US"/><a:t>` + t + `</a:t></a:r></a:p></c:rich></c:tx>` +
			`<c:overlay val="0"/></c:title>`)
	}
	sb.WriteString(`<c:autoTitleDeleted val="0"/>`)
	if cd.Type == ChartBar3D {
		sb.WriteString(`<c:view3D><c:rotX val="15"/><c:rotY val="20"/><c:depthPercent val="100"/><c:rAngAx val="1"/></c:view3D>`)
	}
	sb.WriteString(`<c:plotArea><c:layout/>`)

	writeSer := func(series []ChartSeries, offset int) error {
		for i, ser := range series {
			idx := offset + i
			col := WorkbookColumn(idx + 2)
			nameRef := sheetName + `!$` + col + `$1`
			valRef := sheetName + `!$` + col + `$2:$` + col + `$` + strconv.Itoa(lastRow)
			sb.WriteString(`<c:ser><c:idx val="` + strconv.Itoa(idx) + `"/><c:order val="` + strconv.Itoa(idx) + `"/>`)
			name, err := esc(ser.Name)
			if err != nil {
				return &BuildError{Op: "chart", Message: "series name: " + err.Error(), Sentinel: ErrInvalidArgument}
			}
			sb.WriteString(`<c:tx><c:strRef><c:f>` + nameRef + `</c:f>` +
				`<c:strCache><c:ptCount val="1"/><c:pt idx="0"><c:v>` + name + `</c:v></c:pt></c:strCache>` +
				`</c:strRef></c:tx>`)
			// CHART-02 系列级扩展：trendline + errBars，写在 c:tx 与 c:cat 之间。
			if ser.Trendline != nil {
				frag, err := BuildTrendlineFragment(*ser.Trendline)
				if err != nil {
					return annotateChart(err, "series "+strconv.Itoa(i)+".Trendline")
				}
				sb.WriteString(frag)
			}
			if ser.ErrorBars != nil {
				frag, err := BuildErrBarsFragment(*ser.ErrorBars)
				if err != nil {
					return annotateChart(err, "series "+strconv.Itoa(i)+".ErrorBars")
				}
				sb.WriteString(frag)
			}
			if cd.Type == ChartScatter || cd.Type == ChartBubble {
				sb.WriteString(`<c:xVal><c:numRef><c:f>` + catRef + `</c:f>` +
					`<c:numCache><c:formatCode>General</c:formatCode><c:ptCount val="` + strconv.Itoa(n) + `"/>`)
				for j, v := range ser.XValues {
					sb.WriteString(`<c:pt idx="` + strconv.Itoa(j) + `"><c:v>` + ChartNumber(v) + `</c:v></c:pt>`)
				}
				sb.WriteString(`</c:numCache></c:numRef></c:xVal>`)
				sb.WriteString(`<c:yVal><c:numRef><c:f>` + valRef + `</c:f>` +
					`<c:numCache><c:formatCode>General</c:formatCode><c:ptCount val="` + strconv.Itoa(n) + `"/>`)
				for j, v := range ser.Values {
					sb.WriteString(`<c:pt idx="` + strconv.Itoa(j) + `"><c:v>` + ChartNumber(v) + `</c:v></c:pt>`)
				}
				sb.WriteString(`</c:numCache></c:numRef></c:yVal>`)
				if cd.Type == ChartBubble {
					sb.WriteString(`<c:bubbleSize><c:numRef><c:f>` + valRef + `</c:f>` +
						`<c:numCache><c:formatCode>General</c:formatCode><c:ptCount val="` + strconv.Itoa(n) + `"/>`)
					for j, v := range ser.BubbleSizes {
						sb.WriteString(`<c:pt idx="` + strconv.Itoa(j) + `"><c:v>` + ChartNumber(v) + `</c:v></c:pt>`)
					}
					sb.WriteString(`</c:numCache></c:numRef></c:bubbleSize>`)
				}
			} else {
				sb.WriteString(`<c:cat><c:strRef><c:f>` + catRef + `</c:f>` +
					`<c:strCache><c:ptCount val="` + strconv.Itoa(n) + `"/>`)
				for j, cat := range cd.Categories {
					cv, err := esc(cat)
					if err != nil {
						return &BuildError{Op: "chart", Message: "category: " + err.Error(), Sentinel: ErrInvalidArgument}
					}
					sb.WriteString(`<c:pt idx="` + strconv.Itoa(j) + `"><c:v>` + cv + `</c:v></c:pt>`)
				}
				sb.WriteString(`</c:strCache></c:strRef></c:cat>`)
				sb.WriteString(`<c:val><c:numRef><c:f>` + valRef + `</c:f>` +
					`<c:numCache><c:formatCode>General</c:formatCode>` +
					`<c:ptCount val="` + strconv.Itoa(n) + `"/>`)
				for j, v := range ser.Values {
					sb.WriteString(`<c:pt idx="` + strconv.Itoa(j) + `"><c:v>` + ChartNumber(v) + `</c:v></c:pt>`)
				}
				sb.WriteString(`</c:numCache></c:numRef></c:val>`)
				if cd.Type == ChartLine {
					sb.WriteString(`<c:smooth val="0"/>`)
				}
			}
			sb.WriteString(`</c:ser>`)
		}
		return nil
	}

	barGrouping := "clustered"
	if cd.BarGrouping != "" {
		barGrouping = cd.BarGrouping
	}

	dLblsFragment := ""
	if cd.DataLabel != nil && cd.DataLabel.Show {
		frag, err := BuildChartDataLabelFragment(*cd.DataLabel)
		if err != nil {
			return "", annotateChart(err, "ChartDataLabel")
		}
		dLblsFragment = frag
	}

	switch cd.Type {
	case ChartBar:
		sb.WriteString(`<c:barChart><c:barDir val="col"/><c:grouping val="` + barGrouping + `"/><c:varyColors val="0"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:gapWidth val="150"/>` +
			`<c:axId val="` + strconv.Itoa(catAxID) + `"/>` +
			`<c:axId val="` + strconv.Itoa(valAxID) + `"/></c:barChart>`)
		if len(cd.LineSeries) > 0 {
			lineCatID, lineValID := catAxID, valAxID
			if cd.SecondaryAxis {
				lineCatID, lineValID = catAxID+2, valAxID+2
			}
			sb.WriteString(`<c:lineChart><c:grouping val="standard"/><c:varyColors val="0"/>`)
			if err := writeSer(cd.LineSeries, len(cd.Series)); err != nil {
				return "", err
			}
			sb.WriteString(`<c:marker val="1"/>` +
				`<c:axId val="` + strconv.Itoa(lineCatID) + `"/>` +
				`<c:axId val="` + strconv.Itoa(lineValID) + `"/></c:lineChart>`)
		}
		if len(cd.AreaSeries) > 0 {
			areaCatID, areaValID := catAxID, valAxID
			if cd.AreaSecondaryAxis {
				areaCatID, areaValID = catAxID+2, valAxID+2
			}
			sb.WriteString(`<c:areaChart><c:grouping val="standard"/><c:varyColors val="0"/>`)
			if err := writeSer(cd.AreaSeries, len(cd.Series)+len(cd.LineSeries)); err != nil {
				return "", err
			}
			sb.WriteString(`<c:axId val="` + strconv.Itoa(areaCatID) + `"/><c:axId val="` + strconv.Itoa(areaValID) + `"/></c:areaChart>`)
		}

	case ChartLine:
		sb.WriteString(`<c:lineChart><c:grouping val="standard"/><c:varyColors val="0"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:marker val="1"/>` +
			`<c:axId val="` + strconv.Itoa(catAxID) + `"/>` +
			`<c:axId val="` + strconv.Itoa(valAxID) + `"/></c:lineChart>`)
	case ChartPie:
		sb.WriteString(`<c:pieChart><c:varyColors val="1"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:firstSliceAng val="0"/></c:pieChart>`)
	case ChartDoughnut:
		sb.WriteString(`<c:doughnutChart><c:varyColors val="1"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:firstSliceAng val="0"/><c:holeSize val="50"/></c:doughnutChart>`)
	case ChartArea:
		sb.WriteString(`<c:areaChart><c:grouping val="standard"/><c:varyColors val="0"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:axId val="` + strconv.Itoa(catAxID) + `"/><c:axId val="` + strconv.Itoa(valAxID) + `"/></c:areaChart>`)
	case ChartRadar:
		sb.WriteString(`<c:radarChart><c:radarStyle val="marker"/><c:varyColors val="0"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:axId val="` + strconv.Itoa(catAxID) + `"/><c:axId val="` + strconv.Itoa(valAxID) + `"/></c:radarChart>`)
	case ChartBar3D:
		sb.WriteString(`<c:bar3DChart><c:barDir val="col"/><c:grouping val="` + barGrouping + `"/><c:varyColors val="0"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:gapWidth val="150"/><c:gapDepth val="150"/><c:shape val="box"/>` +
			`<c:axId val="` + strconv.Itoa(catAxID) + `"/><c:axId val="` + strconv.Itoa(valAxID) + `"/></c:bar3DChart>`)
	case ChartScatter:
		sb.WriteString(`<c:scatterChart><c:scatterStyle val="lineMarker"/><c:varyColors val="0"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:axId val="` + strconv.Itoa(catAxID) + `"/><c:axId val="` + strconv.Itoa(valAxID) + `"/></c:scatterChart>`)
	case ChartBubble:
		sb.WriteString(`<c:bubbleChart><c:varyColors val="0"/><c:bubbleScale val="100"/><c:showNegBubbles val="0"/>`)
		if err := writeSer(cd.Series, 0); err != nil {
			return "", err
		}
		if dLblsFragment != "" {
			sb.WriteString(dLblsFragment)
		}
		sb.WriteString(`<c:axId val="` + strconv.Itoa(catAxID) + `"/><c:axId val="` + strconv.Itoa(valAxID) + `"/></c:bubbleChart>`)
	}
	if cd.Type == ChartBar || cd.Type == ChartLine || cd.Type == ChartArea || cd.Type == ChartRadar || cd.Type == ChartBar3D {
		axOpts := ChartAxisOptions{}
		if cd.Axes != nil {
			axOpts = *cd.Axes
		}
		sb.WriteString(BuildCatOrDateAxFragment(axOpts, catAxID, valAxID))
		sb.WriteString(BuildValAxFragment(axOpts, valAxID, catAxID))
		if cd.SecondaryAxis || cd.AreaSecondaryAxis {
			sb.WriteString(`<c:catAx><c:axId val="` + strconv.Itoa(catAxID+2) + `"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="1"/><c:axPos val="b"/><c:crossAx val="` + strconv.Itoa(valAxID+2) + `"/></c:catAx>`)
			secOpts := axOpts
			secOpts.Position = "r"
			sb.WriteString(BuildValAxFragment(secOpts, valAxID+2, catAxID+2))
		}
	} else if cd.Type == ChartScatter || cd.Type == ChartBubble {
		axOpts := ChartAxisOptions{}
		if cd.Axes != nil {
			axOpts = *cd.Axes
		}
		sb.WriteString(BuildValAxFragment(axOpts, catAxID, valAxID))
		sb.WriteString(BuildValAxFragment(axOpts, valAxID, catAxID))
	}
	sb.WriteString(`</c:plotArea>`)
	if cd.LegendPosition != "" || len(cd.LegendHiddenSeries) > 0 || cd.LegendOverlay || cd.LegendFontSize > 0 || cd.LegendFontFamily != "" {
		sb.WriteString(`<c:legend>`)
		if cd.LegendPosition != "" {
			sb.WriteString(`<c:legendPos val="` + cd.LegendPosition + `"/>`)
		}
		for _, i := range cd.LegendHiddenSeries {
			sb.WriteString(`<c:legendEntry><c:idx val="` + strconv.Itoa(i) + `"/><c:delete val="1"/></c:legendEntry>`)
		}
		overlay := "0"
		if cd.LegendOverlay {
			overlay = "1"
		}
		sb.WriteString(`<c:overlay val="` + overlay + `"/>`)
		if cd.LegendFontSize > 0 || cd.LegendFontFamily != "" {
			sb.WriteString(`<c:txPr><a:bodyPr/><a:lstStyle/><a:p><a:pPr><a:defRPr`)
			if cd.LegendFontSize > 0 {
				sb.WriteString(` sz="` + strconv.Itoa(cd.LegendFontSize*100) + `"`)
			}
			if cd.LegendFontFamily != "" {
				face, err := xmlstore.EscapeAttrValue(cd.LegendFontFamily, '"')
				if err != nil {
					return "", &BuildError{Op: "chart", Message: "legend font: " + err.Error(), Sentinel: ErrInvalidArgument}
				}
				sb.WriteString(`><a:latin typeface="` + face + `"/></a:defRPr>`)
			} else {
				sb.WriteString(`/>`)
			}
			sb.WriteString(`</a:pPr><a:endParaRPr lang="en-US"/></a:p></c:txPr>`)
		}
		sb.WriteString(`</c:legend>`)
	}
	sb.WriteString(`<c:plotVisOnly val="1"/><c:dispBlanksAs val="gap"/>`)
	sb.WriteString(`</c:chart></c:chartSpace>`)
	return sb.String(), nil
}
