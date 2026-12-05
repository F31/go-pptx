package chart

import (
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// PatchChartData 对既有 chartSpace 做数据节点定向补丁，保留标题以外的
// 非数据节点（样式/标签/趋势线/未知扩展等）。仅用于 SetData 的非规范布局
// 路径；规范布局仍由 BuildChartSpaceXML 整体重建。
//
// 当前支持：图表类型不变、各组系列数量不变；类别长度、系列值与名称可变。
// 结构不兼容统一返回 ErrUnsupportedFormat，由根包映射为 ErrUnsupportedEdit。
func PatchChartData(doc *xmlstore.XMLDocument, root *xmlstore.NodeRecord, cd ChartData, sheetName string) ([]xmlstore.SpanPatch, error) {
	chart := childOfKind(doc, root, nsChartML, "chart", 0)
	if chart == nil {
		return nil, patchErr("missing c:chart")
	}
	plotArea := childOfKind(doc, chart, nsChartML, "plotArea", 0)
	if plotArea == nil {
		return nil, patchErr("missing c:plotArea")
	}
	var plots []*xmlstore.NodeRecord
	for _, c := range plotArea.Children {
		cn := doc.Node(c)
		if cn.Namespace == nsChartML {
			if _, ok := ChartTypeFromPlot(cn.Local()); ok {
				plots = append(plots, cn)
			}
		}
	}
	if len(plots) == 0 {
		return nil, patchErr("no supported chart group")
	}
	primary := plots[0]
	primaryType, _ := ChartTypeFromPlot(primary.Local())
	if primaryType != cd.Type {
		return nil, patchErr("chart type changed")
	}
	scatter := cd.Type == ChartScatter || cd.Type == ChartBubble
	n := len(cd.Categories)
	if scatter {
		if len(cd.Series) == 0 {
			return nil, patchErr("missing primary series")
		}
		n = len(cd.Series[0].XValues)
	}
	if n == 0 {
		return nil, patchErr("empty data range")
	}
	lastRow := n + 1
	catRef := sheetName + `!$A$2:$A$` + strconv.Itoa(lastRow)

	patches, err := titlePatches(doc, chart, cd)
	if err != nil {
		return nil, err
	}

	type group struct {
		plot   *xmlstore.NodeRecord
		series []ChartSeries
		offset int
	}
	var groups []group
	mapped := map[string]bool{}
	for _, plot := range plots {
		local := plot.Local()
		var series []ChartSeries
		offset := 0
		switch {
		case plot.ID == primary.ID:
			series = cd.Series
			mapped["primary"] = true
		case primaryType == ChartBar && local == "lineChart":
			series, offset = cd.LineSeries, len(cd.Series)
			mapped["line"] = true
		case primaryType == ChartBar && local == "areaChart":
			series, offset = cd.AreaSeries, len(cd.Series)+len(cd.LineSeries)
			mapped["area"] = true
		case primaryType == ChartBar && local == "barChart":
			series, offset = cd.SecondaryBarSeries, len(cd.Series)+len(cd.LineSeries)+len(cd.AreaSeries)
			mapped["secondaryBar"] = true
		case primaryType == ChartLine && local == "lineChart":
			series, offset = cd.SecondaryLineSeries, len(cd.Series)
			mapped["secondaryLine"] = true
		case primaryType == ChartArea && local == "lineChart":
			series, offset = cd.LineSeries, len(cd.Series)
			mapped["line"] = true
		default:
			return nil, patchErr("unsupported chart group " + local)
		}
		groups = append(groups, group{plot: plot, series: series, offset: offset})
	}
	for name, lenSeries := range map[string]int{
		"primary":       len(cd.Series),
		"line":          len(cd.LineSeries),
		"area":          len(cd.AreaSeries),
		"secondaryLine": len(cd.SecondaryLineSeries),
		"secondaryBar":  len(cd.SecondaryBarSeries),
	} {
		if lenSeries > 0 && !mapped[name] {
			return nil, patchErr("chart group missing for " + name + " series")
		}
	}

	for _, g := range groups {
		var sers []*xmlstore.NodeRecord
		for _, c := range g.plot.Children {
			cn := doc.Node(c)
			if cn.Namespace == nsChartML && cn.Local() == "ser" {
				sers = append(sers, cn)
			}
		}
		if len(sers) != len(g.series) {
			return nil, patchErr("series count change is not supported for non-canonical chart")
		}
		for i, ser := range sers {
			col := WorkbookColumn(g.offset + i + 2)
			nameRef := sheetName + `!$` + col + `$1`
			valRef := sheetName + `!$` + col + `$2:$` + col + `$` + strconv.Itoa(lastRow)
			ps, err := seriesPatches(doc, ser, g.series[i], cd.Categories, nameRef, catRef, valRef, scatter, cd.Type == ChartBubble)
			if err != nil {
				return nil, err
			}
			patches = append(patches, ps...)
		}
	}
	return patches, nil
}

func patchErr(msg string) error {
	return &BuildError{Op: "PatchChartData", Message: msg, Sentinel: ErrUnsupportedFormat}
}

func titlePatches(doc *xmlstore.XMLDocument, chart *xmlstore.NodeRecord, cd ChartData) ([]xmlstore.SpanPatch, error) {
	title := childOfKind(doc, chart, nsChartML, "title", 0)
	frag := ""
	if cd.Title != "" || len(cd.TitleRuns) > 0 {
		f, err := buildAxisTitle(cd.Title, 0, "", 0, cd.TitleRuns)
		if err != nil {
			return nil, err
		}
		frag = f
	}
	if title == nil {
		if frag == "" {
			return nil, nil
		}
		anchor := childOfKind(doc, chart, nsChartML, "autoTitleDeleted", 0)
		if anchor == nil {
			anchor = childOfKind(doc, chart, nsChartML, "plotArea", 0)
		}
		if anchor == nil {
			return nil, patchErr("no title insert point")
		}
		p, err := xmlstore.InsertBefore(anchor, []byte(frag))
		if err != nil {
			return nil, err
		}
		return []xmlstore.SpanPatch{p}, nil
	}
	if frag == "" {
		return []xmlstore.SpanPatch{{
			Start: title.Source.Start, End: title.Source.End,
			Desc: "remove chart title",
		}}, nil
	}
	if len(cd.TitleRuns) == 0 && NodeText(doc, title) == cd.Title {
		return nil, nil
	}
	return []xmlstore.SpanPatch{{
		Start: title.Source.Start, End: title.Source.End,
		Replacement: []byte(frag), Desc: "replace chart title",
	}}, nil
}

func seriesPatches(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord, cs ChartSeries, cats []string, nameRef, catRef, valRef string, scatter, bubble bool) ([]xmlstore.SpanPatch, error) {
	var patches []xmlstore.SpanPatch
	tx := childOfKind(doc, ser, nsChartML, "tx", 0)
	txFrag, err := buildSeriesTx(cs.Name, nameRef)
	if err != nil {
		return nil, err
	}
	if tx != nil {
		patches = append(patches, replaceNode(tx, txFrag, "chart series name"))
	} else {
		anchor := firstSeriesAnchor(doc, ser)
		p, err := insertBeforeOrAppend(ser, anchor, txFrag)
		if err != nil {
			return nil, err
		}
		patches = append(patches, p)
	}

	if scatter || bubble {
		if p, err := patchNumContainer(doc, ser, "xVal", catRef, cs.XValues, "chart series x values"); err != nil {
			return nil, err
		} else {
			patches = append(patches, p)
		}
		if p, err := patchNumContainer(doc, ser, "yVal", valRef, cs.Values, "chart series y values"); err != nil {
			return nil, err
		} else {
			patches = append(patches, p)
		}
		if bubble {
			if p, err := patchNumContainer(doc, ser, "bubbleSize", valRef, cs.BubbleSizes, "chart series bubble sizes"); err != nil {
				return nil, err
			} else {
				patches = append(patches, p)
			}
		}
		return patches, nil
	}

	cat := childOfKind(doc, ser, nsChartML, "cat", 0)
	catFrag, err := buildCatContainer(catRef, cats)
	if err != nil {
		return nil, err
	}
	if cat != nil {
		patches = append(patches, replaceNode(cat, catFrag, "chart categories"))
	} else {
		val := childOfKind(doc, ser, nsChartML, "val", 0)
		if val == nil {
			return nil, patchErr("series has no c:val")
		}
		p, err := xmlstore.InsertBefore(val, []byte(catFrag))
		if err != nil {
			return nil, err
		}
		patches = append(patches, p)
	}
	p, err := patchNumContainer(doc, ser, "val", valRef, cs.Values, "chart series values")
	if err != nil {
		return nil, err
	}
	patches = append(patches, p)
	return patches, nil
}

func patchNumContainer(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord, local, ref string, vals []float64, desc string) (xmlstore.SpanPatch, error) {
	n := childOfKind(doc, ser, nsChartML, local, 0)
	if n == nil {
		return xmlstore.SpanPatch{}, patchErr("series has no c:" + local)
	}
	frag, err := buildNumContainer(local, ref, vals, numFormatCode(doc, n))
	if err != nil {
		return xmlstore.SpanPatch{}, err
	}
	return replaceNode(n, frag, desc), nil
}

func replaceNode(n *xmlstore.NodeRecord, frag, desc string) xmlstore.SpanPatch {
	return xmlstore.SpanPatch{Start: n.Source.Start, End: n.Source.End, Replacement: []byte(frag), Desc: desc}
}

func firstSeriesAnchor(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord) *xmlstore.NodeRecord {
	for _, c := range ser.Children {
		cn := doc.Node(c)
		if cn.Namespace == nsChartML && (cn.Local() == "idx" || cn.Local() == "order") {
			continue
		}
		return cn
	}
	return nil
}

func insertBeforeOrAppend(parent, anchor *xmlstore.NodeRecord, frag string) (xmlstore.SpanPatch, error) {
	if anchor != nil {
		return xmlstore.InsertBefore(anchor, []byte(frag))
	}
	return xmlstore.AppendChild(parent, []byte(frag))
}

func buildSeriesTx(name, ref string) (string, error) {
	esc, err := xmlstore.EscapeText(name)
	if err != nil {
		return "", &BuildError{Op: "PatchChartData", Message: "series name: " + err.Error(), Sentinel: ErrInvalidArgument}
	}
	refEsc, err := xmlstore.EscapeText(ref)
	if err != nil {
		return "", &BuildError{Op: "PatchChartData", Message: "series reference: " + err.Error(), Sentinel: ErrInvalidArgument}
	}
	return `<c:tx><c:strRef><c:f>` + refEsc + `</c:f><c:strCache><c:ptCount val="1"/>` +
		`<c:pt idx="0"><c:v>` + esc + `</c:v></c:pt></c:strCache></c:strRef></c:tx>`, nil
}

func buildCatContainer(ref string, cats []string) (string, error) {
	refEsc, err := xmlstore.EscapeText(ref)
	if err != nil {
		return "", &BuildError{Op: "PatchChartData", Message: "category reference: " + err.Error(), Sentinel: ErrInvalidArgument}
	}
	var sb strings.Builder
	sb.WriteString(`<c:cat><c:strRef><c:f>` + refEsc + `</c:f><c:strCache><c:ptCount val="` + strconv.Itoa(len(cats)) + `"/>`)
	for i, cat := range cats {
		esc, err := xmlstore.EscapeText(cat)
		if err != nil {
			return "", &BuildError{Op: "PatchChartData", Message: "category: " + err.Error(), Sentinel: ErrInvalidArgument}
		}
		sb.WriteString(`<c:pt idx="` + strconv.Itoa(i) + `"><c:v>` + esc + `</c:v></c:pt>`)
	}
	sb.WriteString(`</c:strCache></c:strRef></c:cat>`)
	return sb.String(), nil
}

func buildNumContainer(local, ref string, vals []float64, format string) (string, error) {
	refEsc, err := xmlstore.EscapeText(ref)
	if err != nil {
		return "", &BuildError{Op: "PatchChartData", Message: "value reference: " + err.Error(), Sentinel: ErrInvalidArgument}
	}
	if format == "" {
		format = "General"
	}
	formatEsc, err := xmlstore.EscapeText(format)
	if err != nil {
		return "", &BuildError{Op: "PatchChartData", Message: "number format: " + err.Error(), Sentinel: ErrInvalidArgument}
	}
	var sb strings.Builder
	sb.WriteString(`<c:` + local + `><c:numRef><c:f>` + refEsc + `</c:f><c:numCache>`)
	sb.WriteString(`<c:formatCode>` + formatEsc + `</c:formatCode>`)
	sb.WriteString(`<c:ptCount val="` + strconv.Itoa(len(vals)) + `"/>`)
	for i, v := range vals {
		sb.WriteString(`<c:pt idx="` + strconv.Itoa(i) + `"><c:v>` + ChartNumber(v) + `</c:v></c:pt>`)
	}
	sb.WriteString(`</c:numCache></c:numRef></c:` + local + `>`)
	return sb.String(), nil
}

func numFormatCode(doc *xmlstore.XMLDocument, n *xmlstore.NodeRecord) string {
	if n == nil {
		return ""
	}
	for _, local := range []string{"numRef", "numLit"} {
		ref := childOfKind(doc, n, nsChartML, local, 0)
		if ref == nil {
			continue
		}
		cache := ref
		if local == "numRef" {
			cache = childOfKind(doc, ref, nsChartML, "numCache", 0)
		}
		if cache == nil {
			continue
		}
		if fc := childOfKind(doc, cache, nsChartML, "formatCode", 0); fc != nil {
			return nodeText(doc, fc)
		}
	}
	return ""
}
