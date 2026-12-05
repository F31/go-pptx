package chart

import (
	"sort"
	"strconv"

	"github.com/F31/go-pptx/v2/internal/textutil"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// parse + canonical helpers。所有函数零依赖根包类型，与 root 包同名私有
// helper 同源——把 chart 内部遍历逻辑下移到 internal/chart，让 chart Part
// 字面输出与读取双侧逻辑集中。
//
// ADR-017 第三批：实现搬到 internal/chart；根包保留薄包装。

// childOfKind 返回 parent 下第 nth 个（0 基）ns/local 匹配的子元素。
//
// 实现已下沉至 xmlstore.ChildOfKind（供根包与本包共用），语义锁死：
// nth=0 取首个匹配，nth>=匹配数返回 nil。
func childOfKind(doc *xmlstore.XMLDocument, parent *xmlstore.NodeRecord, ns, local string, nth int) *xmlstore.NodeRecord {
	return xmlstore.ChildOfKind(doc, parent, ns, local, nth)
}

// childText 返回第 nth 个 ns/local 匹配子元素的 val 属性文本。
func childText(doc *xmlstore.XMLDocument, parent *xmlstore.NodeRecord, ns, local string, nth int) string {
	n := childOfKind(doc, parent, ns, local, nth)
	if n == nil {
		return ""
	}
	v, _ := n.Attr("", "val")
	return v
}

// strIn 是 chart 内部的字符串白名单判定辅助（与 root 包同名私有 helper
// 同源）。导出给本包内调用，不污染公共 API 表面。
func strIn(s string, list ...string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// nodeText 读取元素文本内容（实体解码；自闭合元素返回空串）。
//
// 关键：c:v / a:t / spreadsheetml t 的值都在**标签之间**而非属性里，
// 必须取 Original()[OpenEnd:CloseStart]；用 Attr("val") 会永远读空。
func nodeText(doc *xmlstore.XMLDocument, n *xmlstore.NodeRecord) string {
	if n == nil || n.SelfClosing() {
		return ""
	}
	return textutil.XmlUnescape(string(doc.Original()[n.OpenEnd:n.CloseStart]))
}

// NodeText 拼接子树内全部 a:t 文本（用于 c:title/c:tx/c:rich）。
func NodeText(doc *xmlstore.XMLDocument, n *xmlstore.NodeRecord) string {
	if n == nil {
		return ""
	}
	var sb []byte
	var walk func(n *xmlstore.NodeRecord)
	walk = func(n *xmlstore.NodeRecord) {
		if n.Namespace == nsDrawingML && n.Local() == "t" {
			sb = append(sb, nodeText(doc, n)...)
		}
		for _, cid := range n.Children {
			walk(doc.Node(cid))
		}
	}
	walk(n)
	return string(sb)
}

// ParseChartSpace 读回受限图表数据（CHART-01/CHART-02 R 档）。
func ParseChartSpace(doc *xmlstore.XMLDocument, root *xmlstore.NodeRecord) (ChartData, error) {
	chart := childOfKind(doc, root, nsChartML, "chart", 0)
	if chart == nil {
		return ChartData{}, &BuildError{Op: "ParseChartSpace", Message: "missing c:chart", Sentinel: ErrUnsupportedFormat}
	}
	cd := ChartData{}
	// 标题
	if title := childOfKind(doc, chart, nsChartML, "title", 0); title != nil {
		if tx := childOfKind(doc, title, nsChartML, "tx", 0); tx != nil {
			if rich := childOfKind(doc, tx, nsChartML, "rich", 0); rich != nil {
				cd.Title = NodeText(doc, rich)
			}
		}
		cd.TitleRuns = titleRuns(doc, title)
	}
	// plotArea 下的图表组元素决定图表类型
	plotArea := childOfKind(doc, chart, nsChartML, "plotArea", 0)
	if plotArea == nil {
		return ChartData{}, &BuildError{Op: "ParseChartSpace", Message: "missing c:plotArea", Sentinel: ErrUnsupportedFormat}
	}
	var plot *xmlstore.NodeRecord
	for _, c := range plotArea.Children {
		cn := doc.Node(c)
		if cn.Namespace != nsChartML {
			continue
		}
		if _, ok := ChartTypeFromPlot(cn.Local()); ok {
			if plot == nil {
				plot = cn
			}
			// 组合图（多个图表组）：读取首个受限组，其余忽略。
		}
	}
	if plot == nil {
		return ChartData{}, &BuildError{Op: "ParseChartSpace", Message: "no supported chart group (bar/line/pie/doughnut/area/radar/bar3D/scatter/bubble)", Sentinel: ErrUnsupportedFormat}
	}
	cd.Type, _ = ChartTypeFromPlot(plot.Local())
	if cd.Type == ChartBar || cd.Type == ChartBar3D {
		for _, c := range plot.Children {
			cn := doc.Node(c)
			if cn.Namespace == nsChartML && cn.Local() == "grouping" {
				cd.BarGrouping, _ = cn.Attr("", "val")
			}
		}
	}
	// plot 与原 chart.go 行为锁死：仅读首个受限组，组合图其余 group 忽略。
	// 图表级 c:dLbls 是**图表组**的子元素（barChart/lineChart/pieChart），
	// 不是 c:plotArea 的直接子元素（与 build 侧对称）。
	if dl := childOfKind(doc, plot, nsChartML, "dLbls", 0); dl != nil {
		cd.DataLabel = ParseChartDLbls(doc, dl)
	}
	// 系列
	for _, c := range plot.Children {
		cn := doc.Node(c)
		if cn.Namespace != nsChartML {
			continue
		}
		if cn.Local() != "ser" {
			continue
		}
		cs := ChartSeries{Name: SerName(doc, cn)}
		// 首个成功解析出类别的系列决定全局类别（后续系列不覆盖）。
		if cat, ok := SerCategories(doc, cn); ok && len(cd.Categories) == 0 {
			cd.Categories = cat
		}
		if cd.Type == ChartScatter || cd.Type == ChartBubble {
			cs.XValues = SerNumeric(doc, cn, "xVal")
			cs.Values = SerNumeric(doc, cn, "yVal")
			if cd.Type == ChartBubble {
				cs.BubbleSizes = SerNumeric(doc, cn, "bubbleSize")
			}
		} else {
			cs.Values = SerValues(doc, cn)
		}
		if tr := childOfKind(doc, cn, nsChartML, "trendline", 0); tr != nil {
			cs.Trendline = ParseChartTrendline(doc, tr)
		}
		if eb := childOfKind(doc, cn, nsChartML, "errBars", 0); eb != nil {
			cs.ErrorBars = ParseChartErrBars(doc, eb)
		}
		if dl := childOfKind(doc, cn, nsChartML, "dLbls", 0); dl != nil {
			cs.DataLabel = ParseChartDLbls(doc, dl)
		}
		if st := parseSeriesStyle(doc, cn); st != nil {
			cs.Style = st
		}
		if mk := parseSeriesMarker(doc, cn); mk != nil {
			cs.Marker = mk
		}
		cd.Series = append(cd.Series, cs)
	}
	if cd.Type == ChartLine {
		for _, c := range plotArea.Children {
			cn := doc.Node(c)
			if cn.Namespace != nsChartML || cn.Local() != "lineChart" || cn.ID == plot.ID {
				continue
			}
			cd.SecondaryAxis = true
			for _, sc := range cn.Children {
				sn := doc.Node(sc)
				if sn.Namespace != nsChartML || sn.Local() != "ser" {
					continue
				}
				cs := ChartSeries{Name: SerName(doc, sn), Values: SerValues(doc, sn)}
				if tr := childOfKind(doc, sn, nsChartML, "trendline", 0); tr != nil {
					cs.Trendline = ParseChartTrendline(doc, tr)
				}
				if eb := childOfKind(doc, sn, nsChartML, "errBars", 0); eb != nil {
					cs.ErrorBars = ParseChartErrBars(doc, eb)
				}
				if dl := childOfKind(doc, sn, nsChartML, "dLbls", 0); dl != nil {
					cs.DataLabel = ParseChartDLbls(doc, dl)
				}
				if st := parseSeriesStyle(doc, sn); st != nil {
					cs.Style = st
				}
				if mk := parseSeriesMarker(doc, sn); mk != nil {
					cs.Marker = mk
				}
				cd.SecondaryLineSeries = append(cd.SecondaryLineSeries, cs)
			}
		}
	}
	if cd.Type == ChartBar {
		for _, c := range plotArea.Children {
			cn := doc.Node(c)
			if cn.Namespace != nsChartML || cn.Local() != "barChart" || cn.ID == plot.ID {
				continue
			}
			for _, sc := range cn.Children {
				sn := doc.Node(sc)
				if sn.Namespace != nsChartML || sn.Local() != "ser" {
					continue
				}
				cs := ChartSeries{Name: SerName(doc, sn), Values: SerValues(doc, sn)}
				if tr := childOfKind(doc, sn, nsChartML, "trendline", 0); tr != nil {
					cs.Trendline = ParseChartTrendline(doc, tr)
				}
				if eb := childOfKind(doc, sn, nsChartML, "errBars", 0); eb != nil {
					cs.ErrorBars = ParseChartErrBars(doc, eb)
				}
				if dl := childOfKind(doc, sn, nsChartML, "dLbls", 0); dl != nil {
					cs.DataLabel = ParseChartDLbls(doc, dl)
				}
				if st := parseSeriesStyle(doc, sn); st != nil {
					cs.Style = st
				}
				if mk := parseSeriesMarker(doc, sn); mk != nil {
					cs.Marker = mk
				}
				cd.SecondaryBarSeries = append(cd.SecondaryBarSeries, cs)
			}
		}
	}
	if cd.Type == ChartBar {
		for _, c := range plotArea.Children {
			cn := doc.Node(c)
			if cn.Namespace != nsChartML || cn.Local() != "lineChart" {
				continue
			}
			for _, sc := range cn.Children {
				sn := doc.Node(sc)
				if sn.Namespace != nsChartML || sn.Local() != "ser" {
					continue
				}
				cs := ChartSeries{Name: SerName(doc, sn), Values: SerValues(doc, sn)}
				if tr := childOfKind(doc, sn, nsChartML, "trendline", 0); tr != nil {
					cs.Trendline = ParseChartTrendline(doc, tr)
				}
				if eb := childOfKind(doc, sn, nsChartML, "errBars", 0); eb != nil {
					cs.ErrorBars = ParseChartErrBars(doc, eb)
				}
				if dl := childOfKind(doc, sn, nsChartML, "dLbls", 0); dl != nil {
					cs.DataLabel = ParseChartDLbls(doc, dl)
				}
				if st := parseSeriesStyle(doc, sn); st != nil {
					cs.Style = st
				}
				if mk := parseSeriesMarker(doc, sn); mk != nil {
					cs.Marker = mk
				}
				cd.LineSeries = append(cd.LineSeries, cs)
			}
		}
	}
	if cd.Type == ChartArea {
		areaID := firstAxID(doc, plot)
		for _, c := range plotArea.Children {
			cn := doc.Node(c)
			if cn.Namespace != nsChartML || cn.Local() != "lineChart" {
				continue
			}
			if firstAxID(doc, cn) != areaID {
				cd.SecondaryAxis = true
			}
			for _, sc := range cn.Children {
				sn := doc.Node(sc)
				if sn.Namespace != nsChartML || sn.Local() != "ser" {
					continue
				}
				cs := ChartSeries{Name: SerName(doc, sn), Values: SerValues(doc, sn)}
				if tr := childOfKind(doc, sn, nsChartML, "trendline", 0); tr != nil {
					cs.Trendline = ParseChartTrendline(doc, tr)
				}
				if eb := childOfKind(doc, sn, nsChartML, "errBars", 0); eb != nil {
					cs.ErrorBars = ParseChartErrBars(doc, eb)
				}
				if dl := childOfKind(doc, sn, nsChartML, "dLbls", 0); dl != nil {
					cs.DataLabel = ParseChartDLbls(doc, dl)
				}
				if st := parseSeriesStyle(doc, sn); st != nil {
					cs.Style = st
				}
				if mk := parseSeriesMarker(doc, sn); mk != nil {
					cs.Marker = mk
				}
				cd.LineSeries = append(cd.LineSeries, cs)
			}
		}
	}
	if cd.Type == ChartBar {
		for _, c := range plotArea.Children {
			cn := doc.Node(c)
			if cn.Namespace != nsChartML || cn.Local() != "areaChart" {
				continue
			}
			for _, sc := range cn.Children {
				sn := doc.Node(sc)
				if sn.Namespace != nsChartML || sn.Local() != "ser" {
					continue
				}
				cs := ChartSeries{Name: SerName(doc, sn), Values: SerValues(doc, sn)}
				if tr := childOfKind(doc, sn, nsChartML, "trendline", 0); tr != nil {
					cs.Trendline = ParseChartTrendline(doc, tr)
				}
				if eb := childOfKind(doc, sn, nsChartML, "errBars", 0); eb != nil {
					cs.ErrorBars = ParseChartErrBars(doc, eb)
				}
				if dl := childOfKind(doc, sn, nsChartML, "dLbls", 0); dl != nil {
					cs.DataLabel = ParseChartDLbls(doc, dl)
				}
				if st := parseSeriesStyle(doc, sn); st != nil {
					cs.Style = st
				}
				if mk := parseSeriesMarker(doc, sn); mk != nil {
					cs.Marker = mk
				}
				cd.AreaSeries = append(cd.AreaSeries, cs)
			}
		}
	}
	if cd.Type == ChartBar {
		barID := firstAxID(doc, plot)
		for _, c := range plotArea.Children {
			cn := doc.Node(c)
			if cn.Namespace != nsChartML {
				continue
			}
			switch cn.Local() {
			case "lineChart":
				cd.SecondaryAxis = firstAxID(doc, cn) != barID
			case "areaChart":
				cd.AreaSecondaryAxis = firstAxID(doc, cn) != barID
			}
		}
	}
	if legend := childOfKind(doc, chart, nsChartML, "legend", 0); legend != nil {
		if pos := childOfKind(doc, legend, nsChartML, "legendPos", 0); pos != nil {
			cd.LegendPosition, _ = pos.Attr("", "val")
		}
		for _, c := range legend.Children {
			cn := doc.Node(c)
			if cn.Namespace != nsChartML || cn.Local() != "legendEntry" {
				continue
			}
			idxNode := childOfKind(doc, cn, nsChartML, "idx", 0)
			delNode := childOfKind(doc, cn, nsChartML, "delete", 0)
			if idxNode == nil || delNode == nil {
				continue
			}
			idxRaw, _ := idxNode.Attr("", "val")
			del, _ := delNode.Attr("", "val")
			idx, err := strconv.Atoi(idxRaw)
			if err == nil && idx >= 0 && (del == "1" || del == "true") {
				cd.LegendHiddenSeries = append(cd.LegendHiddenSeries, idx)
			}
		}
		if layout := childOfKind(doc, legend, nsChartML, "layout", 0); layout != nil {
			if ml := childOfKind(doc, layout, nsChartML, "manualLayout", 0); ml != nil {
				if x, okX := parseAxisFloat(doc, ml, "x"); okX {
					if y, okY := parseAxisFloat(doc, ml, "y"); okY {
						if w, okW := parseAxisFloat(doc, ml, "w"); okW {
							if h, okH := parseAxisFloat(doc, ml, "h"); okH {
								cd.LegendLayout = &ChartLegendLayout{X: x, Y: y, Width: w, Height: h}
							}
						}
					}
				}
			}
		}
		if spPr := childOfKind(doc, legend, nsChartML, "spPr", 0); spPr != nil {
			if childOfKind(doc, spPr, nsDrawingML, "noFill", 0) != nil {
				cd.LegendFill = &ChartLegendFill{NoFill: true}
			} else if sf := childOfKind(doc, spPr, nsDrawingML, "solidFill", 0); sf != nil {
				if srgb := childOfKind(doc, sf, nsDrawingML, "srgbClr", 0); srgb != nil {
					if v, ok := srgb.Attr("", "val"); ok {
						cd.LegendFill = &ChartLegendFill{Color: v}
					}
				}
			}
			if ln := childOfKind(doc, spPr, nsDrawingML, "ln", 0); ln != nil {
				b := &ChartLegendBorder{}
				if w, ok := ln.Attr("", "w"); ok {
					if n, err := strconv.ParseInt(w, 10, 64); err == nil {
						b.Width = n
					}
				}
				if childOfKind(doc, ln, nsDrawingML, "noFill", 0) != nil {
					b.NoLine = true
				} else if sf := childOfKind(doc, ln, nsDrawingML, "solidFill", 0); sf != nil {
					if srgb := childOfKind(doc, sf, nsDrawingML, "srgbClr", 0); srgb != nil {
						b.Color, _ = srgb.Attr("", "val")
					}
				}
				if b.NoLine || b.Color != "" {
					cd.LegendBorder = b
				}
			}
		}
		if ov := childOfKind(doc, legend, nsChartML, "overlay", 0); ov != nil {
			v, _ := ov.Attr("", "val")
			cd.LegendOverlay = v == "1" || v == "true"
		}
		if tx := childOfKind(doc, legend, nsChartML, "txPr", 0); tx != nil {
			if p := childOfKind(doc, tx, nsDrawingML, "p", 0); p != nil {
				if pPr := childOfKind(doc, p, nsDrawingML, "pPr", 0); pPr != nil {
					if rPr := childOfKind(doc, pPr, nsDrawingML, "defRPr", 0); rPr != nil {
						if sz, ok := rPr.Attr("", "sz"); ok {
							if n, err := strconv.Atoi(sz); err == nil {
								cd.LegendFontSize = n / 100
							}
						}
						if latin := childOfKind(doc, rPr, nsDrawingML, "latin", 0); latin != nil {
							cd.LegendFontFamily, _ = latin.Attr("", "typeface")
						}
					}
				}
			}
		}
	}
	cd.Axes = ParseChartAxes(doc, plotArea)
	return cd, nil
}

func firstAxID(doc *xmlstore.XMLDocument, plot *xmlstore.NodeRecord) string {
	for _, c := range plot.Children {
		cn := doc.Node(c)
		if cn.Namespace == nsChartML && cn.Local() == "axId" {
			v, _ := cn.Attr("", "val")
			return v
		}
	}
	return ""
}

func parseSeriesMarker(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord) *ChartMarker {
	mn := childOfKind(doc, ser, nsChartML, "marker", 0)
	if mn == nil {
		return nil
	}
	m := &ChartMarker{}
	if sn := childOfKind(doc, mn, nsChartML, "symbol", 0); sn != nil {
		m.Symbol, _ = sn.Attr("", "val")
	}
	if sz := childOfKind(doc, mn, nsChartML, "size", 0); sz != nil {
		if v, ok := sz.Attr("", "val"); ok {
			m.Size, _ = strconv.Atoi(v)
		}
	}
	if sp := childOfKind(doc, mn, nsChartML, "spPr", 0); sp != nil {
		if sf := childOfKind(doc, sp, nsDrawingML, "solidFill", 0); sf != nil {
			m.Fill = parseChartColor(doc, sf)
		}
		if ln := childOfKind(doc, sp, nsDrawingML, "ln", 0); ln != nil {
			if v, ok := ln.Attr("", "w"); ok {
				m.LineWidth, _ = strconv.ParseInt(v, 10, 64)
			}
			if sf := childOfKind(doc, ln, nsDrawingML, "solidFill", 0); sf != nil {
				m.Line = parseChartColor(doc, sf)
			}
		}
	}
	if m.Symbol == "" && m.Size == 0 && m.Fill.RGB == "" && m.Fill.Scheme == "" && m.Line.RGB == "" && m.Line.Scheme == "" && m.LineWidth == 0 {
		return nil
	}
	return m
}

func parseSeriesStyle(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord) *ChartSeriesStyle {
	sp := childOfKind(doc, ser, nsChartML, "spPr", 0)
	if sp == nil {
		return nil
	}
	st := &ChartSeriesStyle{}
	if sf := childOfKind(doc, sp, nsDrawingML, "solidFill", 0); sf != nil {
		st.Fill = parseChartColor(doc, sf)
	}
	if ln := childOfKind(doc, sp, nsDrawingML, "ln", 0); ln != nil {
		if v, ok := ln.Attr("", "w"); ok {
			st.LineWidth, _ = strconv.ParseInt(v, 10, 64)
		}
		if sf := childOfKind(doc, ln, nsDrawingML, "solidFill", 0); sf != nil {
			st.Line = parseChartColor(doc, sf)
		}
	}
	if st.Fill.RGB == "" && st.Fill.Scheme == "" && st.Line.RGB == "" && st.Line.Scheme == "" && st.LineWidth == 0 {
		return nil
	}
	return st
}

func parseChartColor(doc *xmlstore.XMLDocument, fill *xmlstore.NodeRecord) ChartColor {
	if srgb := childOfKind(doc, fill, nsDrawingML, "srgbClr", 0); srgb != nil {
		v, _ := srgb.Attr("", "val")
		return ChartColor{RGB: v}
	}
	if scheme := childOfKind(doc, fill, nsDrawingML, "schemeClr", 0); scheme != nil {
		v, _ := scheme.Attr("", "val")
		return ChartColor{Scheme: v}
	}
	return ChartColor{}
}

// ParseChartDLbls 读回图表级 c:dLbls。
func ParseChartDLbls(doc *xmlstore.XMLDocument, n *xmlstore.NodeRecord) *ChartDataLabel {
	out := &ChartDataLabel{Show: true}
	for _, cid := range n.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			continue
		}
		switch cn.Local() {
		case "dLblPos":
			out.Position, _ = cn.Attr("", "val")
		case "showVal":
			v, _ := cn.Attr("", "val")
			out.Show = v == "1" || v == "true"
		}
	}
	return out
}

// ParseChartTrendline 读回 c:trendline。
func ParseChartTrendline(doc *xmlstore.XMLDocument, tr *xmlstore.NodeRecord) *ChartTrendline {
	out := &ChartTrendline{}
	out.Name = childText(doc, tr, nsChartML, "name", 0)
	if v := childText(doc, tr, nsChartML, "trendlineType", 0); v != "" {
		out.Type = TrendTypeFromName(v)
	}
	if v := childText(doc, tr, nsChartML, "dispEq", 0); v != "" {
		out.DisplayEq = v == "1" || v == "true"
	}
	if v := childText(doc, tr, nsChartML, "dispRSqr", 0); v != "" {
		out.DisplayRSq = v == "1" || v == "true"
	}
	if v := childText(doc, tr, nsChartML, "intercept", 0); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			out.SetIntercept = true
			out.Intercept = f
		}
	}
	return out
}

// ParseChartErrBars 读回 c:errBars。
func ParseChartErrBars(doc *xmlstore.XMLDocument, eb *xmlstore.NodeRecord) *ChartErrorBars {
	out := &ChartErrorBars{Direction: "both"}
	if n := childOfKind(doc, eb, nsChartML, "errBarType", 0); n != nil {
		v, _ := n.Attr("", "val")
		out.Type = ErrorTypeFromName(v)
	}
	if n := childOfKind(doc, eb, nsChartML, "errDir", 0); n != nil {
		if v, _ := n.Attr("", "val"); v != "" {
			out.Direction = v
		}
	}
	if n := childOfKind(doc, eb, nsChartML, "val", 0); n != nil {
		if v, _ := n.Attr("", "val"); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				out.Value = f
			}
		}
	}
	if n := childOfKind(doc, eb, nsChartML, "noEndCap", 0); n != nil {
		if v, _ := n.Attr("", "val"); v == "1" || v == "true" {
			out.NoEndCap = true
		}
	}
	return out
}

// ParseChartAxes 读回 catAx/dateAx/valAx 扩展配置与轴标题。
func parseChartGridlines(doc *xmlstore.XMLDocument, ax *xmlstore.NodeRecord, local string) *ChartGridlines {
	n := childOfKind(doc, ax, nsChartML, local, 0)
	if n == nil {
		return nil
	}
	g := &ChartGridlines{}
	sp := childOfKind(doc, n, nsChartML, "spPr", 0)
	if sp == nil {
		return g
	}
	ln := childOfKind(doc, sp, nsDrawingML, "ln", 0)
	if ln == nil {
		return g
	}
	if v, ok := ln.Attr("", "w"); ok {
		g.Width, _ = strconv.ParseInt(v, 10, 64)
	}
	if childOfKind(doc, ln, nsDrawingML, "noFill", 0) != nil {
		g.NoLine = true
	} else if sf := childOfKind(doc, ln, nsDrawingML, "solidFill", 0); sf != nil {
		g.Line = parseChartColor(doc, sf)
	}
	return g
}

func parseNumFmt(doc *xmlstore.XMLDocument, ax *xmlstore.NodeRecord) string {
	n := childOfKind(doc, ax, nsChartML, "numFmt", 0)
	if n == nil {
		return ""
	}
	v, _ := n.Attr("", "formatCode")
	return v
}

func ParseChartAxes(doc *xmlstore.XMLDocument, plotArea *xmlstore.NodeRecord) *ChartAxisOptions {
	out := &ChartAxisOptions{}
	catAx := childOfKind(doc, plotArea, nsChartML, "catAx", 0)
	if catAx == nil {
		if dateAx := childOfKind(doc, plotArea, nsChartML, "dateAx", 0); dateAx != nil {
			out.CategoryAsDate = true
			catAx = dateAx
		}
	}
	if catAx != nil {
		if p, ok := catAx.Attr("", "axPos"); ok {
			out.Position = p
		}
		out.CategoryMajorGridlines = parseChartGridlines(doc, catAx, "majorGridlines")
		out.CategoryMinorGridlines = parseChartGridlines(doc, catAx, "minorGridlines")
		out.CategoryNumberFormat = parseNumFmt(doc, catAx)
		out.CategoryTitle, out.CategoryTitleFontSize, out.CategoryTitleFontFamily, out.CategoryTitleRotation = parseAxisTitle(doc, catAx)
		out.CategoryTitleRuns = axisTitleRuns(doc, catAx)
		if out.CategoryTitle != "" {
			out.TitleFontSize, out.TitleFontFamily = out.CategoryTitleFontSize, out.CategoryTitleFontFamily
		}
	}
	var cats []*xmlstore.NodeRecord
	for _, cid := range plotArea.Children {
		cn := doc.Node(cid)
		if cn.Namespace == nsChartML && (cn.Local() == "catAx" || cn.Local() == "dateAx") {
			cats = append(cats, cn)
		}
	}
	if len(cats) > 1 {
		out.SecondaryCategoryTitle, _, _, out.SecondaryCategoryTitleRotation = parseAxisTitle(doc, cats[1])
	}
	var vals []*xmlstore.NodeRecord
	for _, cid := range plotArea.Children {
		cn := doc.Node(cid)
		if cn.Namespace == nsChartML && cn.Local() == "valAx" {
			vals = append(vals, cn)
		}
	}
	if len(vals) > 0 {
		valAx := vals[0]
		if n := childOfKind(doc, valAx, nsChartML, "scaling", 0); n != nil {
			if lb := childOfKind(doc, n, nsChartML, "logBase", 0); lb != nil {
				v, _ := lb.Attr("", "val")
				if p, err := strconv.Atoi(v); err == nil {
					out.ValueLogBase = p
				}
			}
		}
		if v := childText(doc, valAx, nsChartML, "min", 0); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				out.Min = NewOptional(f)
			}
		}
		if v := childText(doc, valAx, nsChartML, "max", 0); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				out.Max = NewOptional(f)
			}
		}
		if p, ok := valAx.Attr("", "axPos"); ok {
			out.Position = p
		}
		out.ValueMajorGridlines = parseChartGridlines(doc, valAx, "majorGridlines")
		out.ValueMinorGridlines = parseChartGridlines(doc, valAx, "minorGridlines")
		out.ValueNumberFormat = parseNumFmt(doc, valAx)
		out.ValueTitle, out.ValueTitleFontSize, out.ValueTitleFontFamily, out.ValueTitleRotation = parseAxisTitle(doc, valAx)
		out.ValueTitleRuns = axisTitleRuns(doc, valAx)
		if out.TitleFontSize == 0 && out.TitleFontFamily == "" {
			out.TitleFontSize, out.TitleFontFamily = out.ValueTitleFontSize, out.ValueTitleFontFamily
		}
	}
	if len(vals) > 1 && (childOfKind(doc, plotArea, nsChartML, "scatterChart", 0) != nil ||
		childOfKind(doc, plotArea, nsChartML, "bubbleChart", 0) != nil) {
		out.CategoryTitle, out.CategoryTitleFontSize, out.CategoryTitleFontFamily, out.CategoryTitleRotation = parseAxisTitle(doc, vals[0])
		out.CategoryTitleRuns = axisTitleRuns(doc, vals[0])
		out.TitleFontSize, out.TitleFontFamily = out.CategoryTitleFontSize, out.CategoryTitleFontFamily
		out.CategoryNumberFormat = parseNumFmt(doc, vals[0])
		out.ValueTitle, out.ValueTitleFontSize, out.ValueTitleFontFamily, out.ValueTitleRotation = parseAxisTitle(doc, vals[1])
		out.ValueTitleRuns = axisTitleRuns(doc, vals[1])
		out.ValueNumberFormat = parseNumFmt(doc, vals[1])
	} else if len(vals) > 1 {
		out.SecondaryValueTitle, out.SecondaryValueTitleFontSize, out.SecondaryValueTitleFontFamily, out.SecondaryValueTitleRotation = parseAxisTitle(doc, vals[1])
		out.SecondaryValueTitleRuns = axisTitleRuns(doc, vals[1])
		out.SecondaryValueNumberFormat = parseNumFmt(doc, vals[1])
	}
	return out
}

func parseAxisFloat(doc *xmlstore.XMLDocument, parent *xmlstore.NodeRecord, local string) (float64, bool) {
	v := childText(doc, parent, nsChartML, local, 0)
	if v == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	return f, err == nil
}

func axisTitleRuns(doc *xmlstore.XMLDocument, ax *xmlstore.NodeRecord) []ChartTitleRun {
	return titleRuns(doc, childOfKind(doc, ax, nsChartML, "title", 0))
}

func titleRuns(doc *xmlstore.XMLDocument, title *xmlstore.NodeRecord) []ChartTitleRun {
	if title == nil {
		return nil
	}
	tx := childOfKind(doc, title, nsChartML, "tx", 0)
	if tx == nil {
		return nil
	}
	rich := childOfKind(doc, tx, nsChartML, "rich", 0)
	if rich == nil {
		return nil
	}
	p := childOfKind(doc, rich, nsDrawingML, "p", 0)
	if p == nil {
		return nil
	}
	var runs []ChartTitleRun
	styled := false
	for _, cid := range p.Children {
		rn := doc.Node(cid)
		if rn.Namespace != nsDrawingML || rn.Local() != "r" {
			continue
		}
		r := ChartTitleRun{Text: NodeText(doc, rn)}
		rPr := childOfKind(doc, rn, nsDrawingML, "rPr", 0)
		if rPr != nil {
			if v, ok := rPr.Attr("", "b"); ok && (v == "1" || v == "true") {
				r.Bold, styled = true, true
			}
			if v, ok := rPr.Attr("", "i"); ok && (v == "1" || v == "true") {
				r.Italic, styled = true, true
			}
			if v, ok := rPr.Attr("", "u"); ok && v != "" && v != "none" {
				r.Underline, styled = v, true
			}
			if v, ok := rPr.Attr("", "strike"); ok && v != "" && v != "noStrike" {
				r.Strike, styled = v, true
			}
			if v, ok := rPr.Attr("", "sz"); ok {
				if n, err := strconv.Atoi(v); err == nil {
					r.Size, styled = n/100, true
				}
			}
			if latin := childOfKind(doc, rPr, nsDrawingML, "latin", 0); latin != nil {
				r.FontFamily, _ = latin.Attr("", "typeface")
				styled = r.FontFamily != "" || styled
			}
			if sf := childOfKind(doc, rPr, nsDrawingML, "solidFill", 0); sf != nil {
				if srgb := childOfKind(doc, sf, nsDrawingML, "srgbClr", 0); srgb != nil {
					r.Color, _ = srgb.Attr("", "val")
					styled = r.Color != "" || styled
				} else if scheme := childOfKind(doc, sf, nsDrawingML, "schemeClr", 0); scheme != nil {
					r.SchemeColor, _ = scheme.Attr("", "val")
					styled = r.SchemeColor != "" || styled
				}
			}
		}
		runs = append(runs, r)
	}
	if len(runs) <= 1 && !styled {
		return nil
	}
	return runs
}

func axisTitleText(doc *xmlstore.XMLDocument, ax *xmlstore.NodeRecord) string {
	text, _, _, _ := parseAxisTitle(doc, ax)
	return text
}

func parseAxisTitle(doc *xmlstore.XMLDocument, ax *xmlstore.NodeRecord) (string, int, string, int) {
	title := childOfKind(doc, ax, nsChartML, "title", 0)
	if title == nil {
		return "", 0, "", 0
	}
	text := NodeText(doc, title)
	tx := childOfKind(doc, title, nsChartML, "tx", 0)
	rich := childOfKind(doc, tx, nsChartML, "rich", 0)
	p := childOfKind(doc, rich, nsDrawingML, "p", 0)
	r := childOfKind(doc, p, nsDrawingML, "r", 0)
	rPr := childOfKind(doc, r, nsDrawingML, "rPr", 0)
	if rPr == nil {
		pPr := childOfKind(doc, p, nsDrawingML, "pPr", 0)
		rPr = childOfKind(doc, pPr, nsDrawingML, "defRPr", 0)
	}
	var size int
	var family string
	if rPr != nil {
		if sz, ok := rPr.Attr("", "sz"); ok {
			if n, err := strconv.Atoi(sz); err == nil {
				size = n / 100
			}
		}
		if latin := childOfKind(doc, rPr, nsDrawingML, "latin", 0); latin != nil {
			family, _ = latin.Attr("", "typeface")
		}
	}
	var rotation int
	if bodyPr := childOfKind(doc, rich, nsDrawingML, "bodyPr", 0); bodyPr != nil {
		if rot, ok := bodyPr.Attr("", "rot"); ok {
			if n, err := strconv.Atoi(rot); err == nil {
				rotation = n / 60000
			}
		}
	}
	return text, size, family, rotation
}

// unreadAxisFieldLocals 是 ParseChartAxes 当前**未**提取、但具有轴语义的子元素
// local 名集合（FEAT-002 项 3 降置信子项，ADR-020）。当源图表轴含有这些字段
// 时，说明本库对轴单位/刻度/数字格式的提取不完整，应降低对该图表轴信息完整
// 性的置信度。
//
// 注意：本集合只列"轴语义且本库当前未建模"的字段；纯布局/样式字段（spPr/txPr
// 等）即使存在也不影响数值提取，不计入降置信。
var unreadAxisFieldLocals = map[string]bool{
	"majorUnit":      true, // 主刻度单位
	"minorUnit":      true, // 次刻度单位
	"numFmt":         true, // 数字格式代码（formatCode）
	"majorTickMark":  true, // 主刻度标记
	"minorTickMark":  true, // 次刻度标记
	"majorGridlines": true, // 主网格线
	"minorGridlines": true, // 次网格线
	"dispUnits":      true, // 显示单位
	"tickLblPos":     true, // 刻度标签位置
}

// ChartAxisUnreadFieldNames 返回 plotArea 下 catAx/dateAx/valAx 中本库未提取的
// 轴语义字段 local 名（去重、按字典序排序）。无未提取字段时返回 nil。
//
// 该信息是"降置信"信号的唯一来源：调用方据此判断所提取的轴单位/刻度是否完整
// （FEAT-002 项 3）。本函数零依赖根包类型，与 ParseChartAxes 同源。
func ChartAxisUnreadFieldNames(doc *xmlstore.XMLDocument, root *xmlstore.NodeRecord) []string {
	chart := childOfKind(doc, root, nsChartML, "chart", 0)
	if chart == nil {
		return nil
	}
	plotArea := childOfKind(doc, chart, nsChartML, "plotArea", 0)
	if plotArea == nil {
		return nil
	}
	seen := map[string]bool{}
	var names []string
	for _, lk := range []string{"catAx", "dateAx", "valAx"} {
		ax := childOfKind(doc, plotArea, nsChartML, lk, 0)
		if ax == nil {
			continue
		}
		for _, cid := range ax.Children {
			cn := doc.Node(cid)
			if cn.Namespace != nsChartML {
				continue
			}
			if unreadAxisFieldLocals[cn.Local()] && !seen[cn.Local()] {
				seen[cn.Local()] = true
				names = append(names, cn.Local())
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)
	return names
}

// serName / serCategories / serValues / serCachePoints 读回系列数据的助手，
// 与 root 包 chart.go 中同名私有 helper 同源。

// SerName 读 c:ser/c:tx 下系列名（c:v 字面优先，strCache 首个 pt 兜底）。
func SerName(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord) string {
	tx := childOfKind(doc, ser, nsChartML, "tx", 0)
	if tx == nil {
		return ""
	}
	if v := childOfKind(doc, tx, nsChartML, "v", 0); v != nil {
		return nodeText(doc, v)
	}
	if ref := childOfKind(doc, tx, nsChartML, "strRef", 0); ref != nil {
		if cache := childOfKind(doc, ref, nsChartML, "strCache", 0); cache != nil {
			if pts := CachePoints(doc, cache); len(pts) > 0 {
				return pts[0]
			}
		}
	}
	return ""
}

// SerCategories 读 c:ser/c:cat 下类别字符串；返回 nil 表示仅有 c:val 数值。
//
// 分支优先级与根包历史行为锁死：strRef/strCache → numRef/numCache →
// strLit → numLit。
func SerCategories(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord) ([]string, bool) {
	cat := childOfKind(doc, ser, nsChartML, "cat", 0)
	if cat == nil {
		return nil, false
	}
	if ref := childOfKind(doc, cat, nsChartML, "strRef", 0); ref != nil {
		if cache := childOfKind(doc, ref, nsChartML, "strCache", 0); cache != nil {
			return CachePoints(doc, cache), true
		}
	}
	if ref := childOfKind(doc, cat, nsChartML, "numRef", 0); ref != nil {
		if cache := childOfKind(doc, ref, nsChartML, "numCache", 0); cache != nil {
			return CachePoints(doc, cache), true
		}
	}
	if lit := childOfKind(doc, cat, nsChartML, "strLit", 0); lit != nil {
		return CachePoints(doc, lit), true
	}
	if lit := childOfKind(doc, cat, nsChartML, "numLit", 0); lit != nil {
		return CachePoints(doc, lit), true
	}
	return nil, false
}

// SerValues 读 c:ser/c:val 下数值序列（numRef/numCache 优先，否则 numLit）。
//
// 非数值点补 0（保持与类别等长）——与根包历史行为锁死。
func SerValues(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord) []float64 {
	val := childOfKind(doc, ser, nsChartML, "val", 0)
	if val == nil {
		return nil
	}
	var pts []string
	if ref := childOfKind(doc, val, nsChartML, "numRef", 0); ref != nil {
		if cache := childOfKind(doc, ref, nsChartML, "numCache", 0); cache != nil {
			pts = CachePoints(doc, cache)
		}
	} else if lit := childOfKind(doc, val, nsChartML, "numLit", 0); lit != nil {
		pts = CachePoints(doc, lit)
	}
	out := make([]float64, 0, len(pts))
	for _, p := range pts {
		if f, err := strconv.ParseFloat(p, 64); err == nil {
			out = append(out, f)
		} else {
			out = append(out, 0)
		}
	}
	return out
}

// SerNumeric 读 c:ser 下指定容器（val/xVal/yVal）的数值序列。
func SerNumeric(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord, local string) []float64 {
	val := childOfKind(doc, ser, nsChartML, local, 0)
	if val == nil {
		return nil
	}
	var pts []string
	if ref := childOfKind(doc, val, nsChartML, "numRef", 0); ref != nil {
		if cache := childOfKind(doc, ref, nsChartML, "numCache", 0); cache != nil {
			pts = CachePoints(doc, cache)
		}
	} else if lit := childOfKind(doc, val, nsChartML, "numLit", 0); lit != nil {
		pts = CachePoints(doc, lit)
	}
	out := make([]float64, 0, len(pts))
	for _, p := range pts {
		if f, err := strconv.ParseFloat(p, 64); err == nil {
			out = append(out, f)
		} else {
			out = append(out, 0)
		}
	}
	return out
}

// maxCachePoints 是单个 c:strCache/numCache/strLit/numLit 接受的 c:pt 位置上界。
//
// 必要性：@idx 完全由文件内容决定，而回填需要 make([]string, max+1) 的稠密切片，
// 因此 idx 一旦不受约束，分配量就与输入体积脱钩——idx=1e9 会让单个系列分配约
// 16 GB，idx=MaxInt64 会让 max+1 溢出为负并触发运行时 makeslice panic。该路径
// 由公共 API（ChartShape.Data()）对不可信文件可达，故必须有上界。
//
// 取值依据：Excel 单个系列上限 32,000 个数据点，此处给 2× 余量；越界的点视为
// 畸形并跳过（不参与回填），不臆造补齐、也不让整体读取失败。
const maxCachePoints = 1 << 16

// CachePoints 读 c:strCache/numCache/strLit/numLit 的 c:pt/c:v，
// 按 pt@idx 顺序回填（缺号位补空串）。
func CachePoints(doc *xmlstore.XMLDocument, cache *xmlstore.NodeRecord) []string {
	type point struct {
		idx int
		v   string
	}
	var pts []point
	for _, cid := range cache.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML || cn.Local() != "pt" {
			continue
		}
		idx := 0
		if s, ok := cn.Attr("", "idx"); ok {
			if v, err := strconv.Atoi(s); err == nil {
				idx = v
			}
		}
		// 畸形 idx：负值或越界一律跳过。缺失/越界位置在回填时留空串，与"缺号位补
		// 空串"的既有语义一致，但不会为它扩张切片。
		if idx < 0 || idx >= maxCachePoints {
			continue
		}
		v := childOfKind(doc, cn, nsChartML, "v", 0)
		if v == nil {
			continue
		}
		pts = append(pts, point{idx: idx, v: nodeText(doc, v)})
	}
	if len(pts) == 0 {
		return nil
	}
	max := 0
	for _, p := range pts {
		if p.idx > max {
			max = p.idx
		}
	}
	out := make([]string, max+1)
	for _, p := range pts {
		if p.idx >= 0 && p.idx <= max {
			out[p.idx] = p.v
		}
	}
	return out
}

// ChartTypeFromPlot 由图表组元素名解析类型。
func ChartTypeFromPlot(local string) (ChartType, bool) {
	switch local {
	case "barChart":
		return ChartBar, true
	case "lineChart":
		return ChartLine, true
	case "pieChart":
		return ChartPie, true
	case "doughnutChart":
		return ChartDoughnut, true
	case "areaChart":
		return ChartArea, true
	case "radarChart":
		return ChartRadar, true
	case "bar3DChart":
		return ChartBar3D, true
	case "scatterChart":
		return ChartScatter, true
	case "bubbleChart":
		return ChartBubble, true
	}
	return 0, false
}

// TrendTypeFromName 由 trendlineType val 反查枚举。
func TrendTypeFromName(v string) ChartTrendType {
	switch v {
	case "linear":
		return ChartTrendLinear
	case "log":
		return ChartTrendLogarithmic
	case "exp":
		return ChartTrendExponential
	case "poly":
		return ChartTrendPolynomial
	case "power":
		return ChartTrendPower
	case "movingAvg":
		return ChartTrendMovingAverage
	}
	return ChartTrendLinear
}

// ErrorTypeFromName 由 errBarType val 反查枚举。
func ErrorTypeFromName(v string) ChartErrorType {
	switch v {
	case "stdDev":
		return ChartErrStandardDeviation
	case "stdErr":
		return ChartErrStandardError
	case "fixed":
		return ChartErrFixed
	case "percentage":
		return ChartErrPercentage
	}
	return ChartErrStandardError
}
