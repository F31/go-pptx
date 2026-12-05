package chart

import (
	"strconv"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// Canonical validation helpers（SetData 拒收非规范 chart Part）。
//
// 语义锁死：
//   - 严格白名单：不在白名单的元素 → 非规范（false）；
//   - 客户端重写引入的 spPr/dLbls/trendline 扩展等"超出受限编辑范围"
//     视为非规范，避免部分合并。
//
// ADR-017 第三批：实现搬到 internal/chart，根包保留薄 wrapper。
// 本文件是根包 chart.go 原 canonical* 系列的逐条忠实搬迁——任何白名单
// 差异都会改变 SetData 的拒收边界，禁止"顺手放宽"。

// IsCanonical 判定 chartSpace 是否为受限布局（用于 SetData 拒收）。
//
// chartSpace 子元素：仅 c:chart。
func IsCanonical(doc *xmlstore.XMLDocument, root *xmlstore.NodeRecord) bool {
	chart := childOfKind(doc, root, nsChartML, "chart", 0)
	if chart == nil || len(root.Children) != 1 {
		return false
	}
	chartKids := map[string]int{}
	for _, cid := range chart.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		if !strIn(cn.Local(), "title", "autoTitleDeleted", "view3D", "plotArea", "legend", "plotVisOnly", "dispBlanksAs") {
			return false
		}
		chartKids[cn.Local()]++
	}
	if chartKids["plotArea"] != 1 || chartKids["title"] > 1 || chartKids["autoTitleDeleted"] > 1 ||
		chartKids["plotVisOnly"] > 1 || chartKids["dispBlanksAs"] > 1 || chartKids["view3D"] > 1 || chartKids["legend"] > 1 {
		return false
	}
	if legend := childOfKind(doc, chart, nsChartML, "legend", 0); legend != nil && !CanonicalLegend(doc, legend) {
		return false
	}
	if v := childOfKind(doc, chart, nsChartML, "view3D", 0); v != nil && !CanonicalView3D(doc, v) {
		return false
	}
	// 标题子树：仅 c:tx/c:overlay + a: 富文本骨架。
	if title := childOfKind(doc, chart, nsChartML, "title", 0); title != nil {
		if !CanonicalTitleSubtree(doc, title) {
			return false
		}
	}
	plotArea := childOfKind(doc, chart, nsChartML, "plotArea", 0)
	if plotArea == nil {
		return false
	}
	// plotArea：至多一个 c:layout，一个受限图表组（或 bar+line 组合），
	// 柱/折线需成对轴（catAx/dateAx/valAx）。允许 dateAx 替代 catAx。
	var plots []*xmlstore.NodeRecord
	axCount := map[string]int{}
	for _, cid := range plotArea.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		switch cn.Local() {
		case "layout":
			if len(cn.Children) != 0 {
				return false // 规范布局是 <c:layout/>（空）
			}
		case "catAx", "dateAx", "valAx":
			axCount[cn.Local()]++
		case "barChart", "lineChart", "pieChart", "doughnutChart", "areaChart", "radarChart", "bar3DChart", "scatterChart", "bubbleChart":
			plots = append(plots, cn)
		default:
			return false
		}
	}
	if len(plots) == 0 || len(plots) > 3 {
		return false
	}
	if len(plots) == 2 {
		return canonicalCombo(doc, plots, axCount, plotArea)
	}
	plot := plots[0]
	typ, _ := ChartTypeFromPlot(plot.Local())
	axIDCount := 0
	serCount := 0
	for _, cid := range plot.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		switch cn.Local() {
		case "ser":
			serCount++
			if !CanonicalSer(doc, cn, typ) {
				return false
			}
		case "axId":
			axIDCount++
		default:
			if !plotChildAllowed(typ, cn.Local()) {
				return false
			}
		}
	}
	if serCount == 0 {
		return false
	}
	switch typ {
	case ChartBar, ChartLine, ChartArea, ChartRadar, ChartBar3D:
		// 类别（catAx）或日期（dateAx）恰好 1，valAx 恰好 1。
		catAxes := axCount["catAx"] + axCount["dateAx"]
		if axIDCount != 2 || catAxes != 1 || axCount["valAx"] != 1 {
			return false
		}
	case ChartScatter, ChartBubble:
		if axIDCount != 2 || axCount["catAx"] != 0 || axCount["dateAx"] != 0 || axCount["valAx"] != 2 {
			return false
		}
	case ChartPie, ChartDoughnut:
		if axIDCount != 0 || axCount["catAx"] != 0 || axCount["dateAx"] != 0 || axCount["valAx"] != 0 {
			return false
		}
	}
	// valAx 可携带 logBase / min / max（CHART-02 R 档）；任何未列出子元素
	// 仍走整体拒绝（不部分合并）。
	valAx := childOfKind(doc, plotArea, nsChartML, "valAx", 0)
	if valAx != nil && !CanonicalAxExtensions(doc, valAx, true) {
		return false
	}
	for _, lk := range []string{"catAx", "dateAx"} {
		ax := childOfKind(doc, plotArea, nsChartML, lk, 0)
		if ax != nil && !CanonicalAxExtensions(doc, ax, false) {
			return false
		}
	}
	return true
}

func plotChildAllowed(typ ChartType, local string) bool {
	switch typ {
	case ChartBar:
		return strIn(local, "barDir", "grouping", "varyColors", "gapWidth", "dLbls")
	case ChartLine:
		return strIn(local, "grouping", "varyColors", "marker", "dLbls")
	case ChartPie:
		return strIn(local, "varyColors", "firstSliceAng", "dLbls")
	case ChartDoughnut:
		return strIn(local, "varyColors", "firstSliceAng", "holeSize", "dLbls")
	case ChartArea:
		return strIn(local, "grouping", "varyColors", "dLbls")
	case ChartRadar:
		return strIn(local, "radarStyle", "varyColors", "dLbls")
	case ChartBar3D:
		return strIn(local, "barDir", "grouping", "varyColors", "gapWidth", "gapDepth", "shape", "dLbls")
	case ChartScatter:
		return strIn(local, "scatterStyle", "varyColors", "dLbls")
	case ChartBubble:
		return strIn(local, "varyColors", "bubbleScale", "showNegBubbles", "dLbls")
	}
	return false
}

func canonicalCombo(doc *xmlstore.XMLDocument, plots []*xmlstore.NodeRecord, axCount map[string]int, plotArea *xmlstore.NodeRecord) bool {
	var bars []*xmlstore.NodeRecord
	var overlays []*xmlstore.NodeRecord
	for _, p := range plots {
		switch p.Local() {
		case "barChart":
			bars = append(bars, p)
		case "lineChart", "areaChart":
			overlays = append(overlays, p)
		default:
			return false
		}
	}
	var all []*xmlstore.NodeRecord
	switch {
	case len(bars) == 2 && len(overlays) == 0:
		all = bars
	case len(bars) == 1 && len(overlays) >= 1 && len(overlays) <= 2:
		all = append([]*xmlstore.NodeRecord{bars[0]}, overlays...)
	case len(bars) == 0 && len(overlays) == 2 && overlays[0].Local() == "lineChart" && overlays[1].Local() == "lineChart":
		all = overlays
	case len(bars) == 0 && len(overlays) == 2 && overlays[0].Local() == "areaChart" && overlays[1].Local() == "lineChart":
		all = overlays
	default:
		return false
	}
	serCount := 0
	for _, p := range all {
		typ, _ := ChartTypeFromPlot(p.Local())
		axID := 0
		for _, cid := range p.Children {
			cn := doc.Node(cid)
			if cn.Namespace != nsChartML {
				return false
			}
			switch cn.Local() {
			case "ser":
				serCount++
				if !CanonicalSer(doc, cn, typ) {
					return false
				}
			case "axId":
				axID++
			default:
				if !plotChildAllowed(typ, cn.Local()) {
					return false
				}
			}
		}
		if axID != 2 {
			return false
		}
	}
	if serCount == 0 {
		return false
	}
	cats := axCount["catAx"] + axCount["dateAx"]
	vals := axCount["valAx"]
	if !(cats == 1 && vals == 1) && !(cats == 2 && vals == 2) {
		return false
	}
	for _, cid := range plotArea.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		switch cn.Local() {
		case "valAx":
			if !CanonicalAxExtensions(doc, cn, true) {
				return false
			}
		case "catAx", "dateAx":
			if !CanonicalAxExtensions(doc, cn, false) {
				return false
			}
		}
	}
	return true
}

// CanonicalAxExtensions 校验 catAx/dateAx/valAx 可识别子元素集合。
// allowLogBase=true 时允许 c:logBase（仅值轴）。
func CanonicalAxExtensions(doc *xmlstore.XMLDocument, ax *xmlstore.NodeRecord, allowLogBase bool) bool {
	for _, cid := range ax.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		if !strIn(cn.Local(), "axId", "scaling", "delete", "axPos", "crossAx", "min", "max", "title", "majorGridlines", "minorGridlines", "numFmt") {
			return false
		}
		if (cn.Local() == "majorGridlines" || cn.Local() == "minorGridlines") && !canonicalGridlines(doc, cn) {
			return false
		}
		if cn.Local() == "numFmt" {
			if len(cn.Children) != 0 {
				return false
			}
			v, _ := cn.Attr("", "formatCode")
			if v == "" {
				return false
			}
		}
		if cn.Local() == "title" && !CanonicalTitleSubtree(doc, cn) {
			return false
		}
		if cn.Local() == "scaling" {
			for _, sid := range cn.Children {
				sn := doc.Node(sid)
				if sn.Namespace != nsChartML {
					return false
				}
				if sn.Local() == "logBase" && !allowLogBase {
					return false
				}
				if !strIn(sn.Local(), "orientation", "logBase") {
					return false
				}
			}
		}
	}
	return true
}

func canonicalGridlines(doc *xmlstore.XMLDocument, g *xmlstore.NodeRecord) bool {
	if len(g.Children) == 0 {
		return true
	}
	if len(g.Children) != 1 {
		return false
	}
	sp := doc.Node(g.Children[0])
	if sp.Namespace != nsChartML || sp.Local() != "spPr" || len(sp.Children) != 1 {
		return false
	}
	ln := doc.Node(sp.Children[0])
	if ln.Namespace != nsDrawingML || ln.Local() != "ln" {
		return false
	}
	return canonicalChartLn(doc, ln)
}

// CanonicalLegend 校验 legend 子元素白名单。
func CanonicalLegend(doc *xmlstore.XMLDocument, legend *xmlstore.NodeRecord) bool {
	for _, cid := range legend.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		switch cn.Local() {
		case "legendPos":
			v, _ := cn.Attr("", "val")
			if !strIn(v, "b", "tr", "l", "r", "t") {
				return false
			}
		case "overlay":
		case "legendEntry":
			idx := childOfKind(doc, cn, nsChartML, "idx", 0)
			del := childOfKind(doc, cn, nsChartML, "delete", 0)
			if idx == nil || del == nil {
				return false
			}
		case "txPr":
			if !CanonicalLegendTxPr(doc, cn) {
				return false
			}
		case "layout":
			if !CanonicalLegendLayout(doc, cn) {
				return false
			}
		case "spPr":
			if !CanonicalLegendSpPr(doc, cn) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func CanonicalLegendSpPr(doc *xmlstore.XMLDocument, spPr *xmlstore.NodeRecord) bool {
	seenFill, seenLn := false, false
	for _, cid := range spPr.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsDrawingML {
			return false
		}
		switch cn.Local() {
		case "noFill":
			if seenFill || len(cn.Children) != 0 {
				return false
			}
			seenFill = true
		case "solidFill":
			if seenFill || !canonicalLegendSolidFill(doc, cn) {
				return false
			}
			seenFill = true
		case "ln":
			if seenLn || !canonicalLegendLn(doc, cn) {
				return false
			}
			seenLn = true
		default:
			return false
		}
	}
	return seenFill || seenLn
}

func canonicalLegendSolidFill(doc *xmlstore.XMLDocument, solid *xmlstore.NodeRecord) bool {
	if len(solid.Children) != 1 {
		return false
	}
	srgb := doc.Node(solid.Children[0])
	if srgb.Namespace != nsDrawingML || srgb.Local() != "srgbClr" || len(srgb.Children) != 0 {
		return false
	}
	v, _ := srgb.Attr("", "val")
	return validHexColor(v)
}

func canonicalLegendLn(doc *xmlstore.XMLDocument, ln *xmlstore.NodeRecord) bool {
	noFill := childOfKind(doc, ln, nsDrawingML, "noFill", 0)
	solid := childOfKind(doc, ln, nsDrawingML, "solidFill", 0)
	if (noFill == nil) == (solid == nil) {
		return false
	}
	if noFill != nil {
		return len(ln.Children) == 1 && len(noFill.Children) == 0
	}
	return len(ln.Children) == 1 && canonicalLegendSolidFill(doc, solid)
}

func CanonicalLegendLayout(doc *xmlstore.XMLDocument, layout *xmlstore.NodeRecord) bool {
	ml := childOfKind(doc, layout, nsChartML, "manualLayout", 0)
	if ml == nil || len(layout.Children) != 1 {
		return false
	}
	for _, cid := range ml.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML || !strIn(cn.Local(), "layoutTarget", "xMode", "yMode", "wMode", "hMode", "x", "y", "w", "h") {
			return false
		}
		if len(cn.Children) != 0 {
			return false
		}
		if strIn(cn.Local(), "xMode", "yMode", "wMode", "hMode") {
			v, _ := cn.Attr("", "val")
			if v != "factor" {
				return false
			}
		}
	}
	return true
}

func CanonicalLegendTxPr(doc *xmlstore.XMLDocument, tx *xmlstore.NodeRecord) bool {
	for _, cid := range tx.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsDrawingML || !strIn(cn.Local(), "bodyPr", "lstStyle", "p") {
			return false
		}
		if cn.Local() == "p" {
			for _, pid := range cn.Children {
				pn := doc.Node(pid)
				if pn.Namespace != nsDrawingML || !strIn(pn.Local(), "pPr", "endParaRPr") {
					return false
				}
				if pn.Local() == "pPr" {
					for _, did := range pn.Children {
						dn := doc.Node(did)
						if dn.Namespace != nsDrawingML || dn.Local() != "defRPr" {
							return false
						}
						for _, rid := range dn.Children {
							rn := doc.Node(rid)
							if rn.Namespace != nsDrawingML || rn.Local() != "latin" {
								return false
							}
						}
					}
				}
			}
		}
	}
	return true
}

// CanonicalView3D 校验 3D 视图子元素白名单。
func CanonicalView3D(doc *xmlstore.XMLDocument, v *xmlstore.NodeRecord) bool {
	for _, cid := range v.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML || !strIn(cn.Local(), "rotX", "rotY", "depthPercent", "rAngAx") {
			return false
		}
	}
	return true
}

// CanonicalSer 校验系列子元素是否规范（按类型的白名单）。
// CHART-02：扩展接受 trendline / errBars。
func CanonicalSer(doc *xmlstore.XMLDocument, ser *xmlstore.NodeRecord, typ ChartType) bool {
	for _, cid := range ser.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		ok := strIn(cn.Local(), "idx", "order", "tx", "spPr", "cat", "val", "dLbls", "trendline", "errBars")
		if (typ == ChartLine || typ == ChartScatter || typ == ChartBubble) && cn.Local() == "marker" {
			ok = true
		}
		if typ == ChartLine && cn.Local() == "smooth" {
			ok = true
		}
		if typ == ChartScatter && (cn.Local() == "xVal" || cn.Local() == "yVal") {
			ok = true
		}
		if typ == ChartBubble && (cn.Local() == "xVal" || cn.Local() == "yVal" || cn.Local() == "bubbleSize") {
			ok = true
		}
		if !ok {
			return false
		}
		if cn.Local() == "trendline" && !CanonicalTrendline(doc, cn) {
			return false
		}
		if cn.Local() == "errBars" && !CanonicalErrBars(doc, cn) {
			return false
		}
		if cn.Local() == "spPr" && !canonicalSeriesSpPr(doc, cn) {
			return false
		}
		if cn.Local() == "marker" && !canonicalSeriesMarker(doc, cn) {
			return false
		}
	}
	return true
}

func canonicalSeriesSpPr(doc *xmlstore.XMLDocument, sp *xmlstore.NodeRecord) bool {
	seenFill, seenLn := false, false
	for _, cid := range sp.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsDrawingML {
			return false
		}
		switch cn.Local() {
		case "solidFill":
			if seenFill || !canonicalChartSolidFill(doc, cn) {
				return false
			}
			seenFill = true
		case "ln":
			if seenLn || !canonicalChartLn(doc, cn) {
				return false
			}
			seenLn = true
		default:
			return false
		}
	}
	return seenFill || seenLn
}

func canonicalChartSolidFill(doc *xmlstore.XMLDocument, solid *xmlstore.NodeRecord) bool {
	if len(solid.Children) != 1 {
		return false
	}
	c := doc.Node(solid.Children[0])
	if c.Namespace != nsDrawingML || len(c.Children) != 0 {
		return false
	}
	switch c.Local() {
	case "srgbClr":
		v, _ := c.Attr("", "val")
		return validHexColor(v)
	case "schemeClr":
		v, _ := c.Attr("", "val")
		return strIn(v, "bg1", "tx1", "bg2", "tx2", "accent1", "accent2", "accent3", "accent4", "accent5", "accent6", "hlink", "folHlink", "phClr")
	}
	return false
}

func canonicalChartLn(doc *xmlstore.XMLDocument, ln *xmlstore.NodeRecord) bool {
	if len(ln.Children) == 0 {
		return true
	}
	if noFill := childOfKind(doc, ln, nsDrawingML, "noFill", 0); noFill != nil {
		return len(ln.Children) == 1 && len(noFill.Children) == 0
	}
	solid := childOfKind(doc, ln, nsDrawingML, "solidFill", 0)
	if solid == nil || len(ln.Children) != 1 {
		return false
	}
	return canonicalChartSolidFill(doc, solid)
}

func canonicalSeriesMarker(doc *xmlstore.XMLDocument, m *xmlstore.NodeRecord) bool {
	seenSymbol, seenSize, seenSp := false, false, false
	for _, cid := range m.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		switch cn.Local() {
		case "symbol":
			if seenSymbol {
				return false
			}
			v, _ := cn.Attr("", "val")
			if !markerSymbols[v] {
				return false
			}
			seenSymbol = true
		case "size":
			if seenSize {
				return false
			}
			v, _ := cn.Attr("", "val")
			n, err := strconv.Atoi(v)
			if err != nil || n < 2 || n > 72 {
				return false
			}
			seenSize = true
		case "spPr":
			if seenSp || !canonicalSeriesSpPr(doc, cn) {
				return false
			}
			seenSp = true
		default:
			return false
		}
	}
	return seenSymbol || seenSize || seenSp
}

// CanonicalTrendline 校验 trendline 子元素白名单。
func CanonicalTrendline(doc *xmlstore.XMLDocument, tr *xmlstore.NodeRecord) bool {
	for _, cid := range tr.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		if !strIn(cn.Local(), "name", "trendlineType", "dispEq", "dispRSqr", "intercept") {
			return false
		}
	}
	return true
}

// CanonicalErrBars 校验 errBars 子元素白名单。
func CanonicalErrBars(doc *xmlstore.XMLDocument, eb *xmlstore.NodeRecord) bool {
	for _, cid := range eb.Children {
		cn := doc.Node(cid)
		if cn.Namespace != nsChartML {
			return false
		}
		if !strIn(cn.Local(), "errDir", "errBarType", "val", "noEndCap") {
			return false
		}
	}
	return true
}

// CanonicalTitleSubtree 校验标题子树（c:tx/c:overlay + a: 富文本骨架）。
func CanonicalTitleSubtree(doc *xmlstore.XMLDocument, title *xmlstore.NodeRecord) bool {
	for _, cid := range title.Children {
		cn := doc.Node(cid)
		switch {
		case cn.Namespace == nsChartML && cn.Local() == "overlay":
			continue
		case cn.Namespace == nsChartML && cn.Local() == "tx":
			if !CanonicalRichText(doc, cn) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// CanonicalRichText 校验 c:tx 内的 a: 富文本骨架。
func CanonicalRichText(doc *xmlstore.XMLDocument, tx *xmlstore.NodeRecord) bool {
	rich := childOfKind(doc, tx, nsChartML, "rich", 0)
	if rich == nil || len(tx.Children) != 1 {
		return false
	}
	var walk func(n *xmlstore.NodeRecord) bool
	walk = func(n *xmlstore.NodeRecord) bool {
		if n.Namespace != nsDrawingML ||
			!strIn(n.Local(), "bodyPr", "lstStyle", "p", "pPr", "r", "rPr", "defRPr", "t", "br", "latin", "solidFill", "srgbClr", "schemeClr") {
			return false
		}
		for _, cid := range n.Children {
			if !walk(doc.Node(cid)) {
				return false
			}
		}
		return true
	}
	for _, cid := range rich.Children {
		if !walk(doc.Node(cid)) {
			return false
		}
	}
	return true
}
