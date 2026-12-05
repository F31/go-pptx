package chart

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// CHART-02 fragment / validator helpers。
// 严格白名单：白名单外任何输入都返回 *ValidationError；根包 wrapper
// 把它转换为 *pptx.OperationError 并保持 errors.Is(err, ErrXxx) 链有效。

// 数据标签位置白名单（PowerPoint §9.2 客户端允许值全集）。
var dataLabelPositionAllowed = map[string]bool{
	"ctr":  true,
	"inr":  true,
	"inb":  true,
	"outT": true, "outB": true, "outL": true, "outR": true,
	"t": true, "b": true, "l": true, "r": true,
}

var (
	seriesLabelEmptyOnly = map[string]bool{"": true}
	seriesLabelBar       = map[string]bool{"": true, "ctr": true}
	seriesLabelLine      = map[string]bool{"": true, "ctr": true}
)

func seriesLabelPositions(typ ChartType) map[string]bool {
	switch typ {
	case ChartBar:
		return seriesLabelBar
	case ChartLine:
		return seriesLabelLine
	case ChartArea, ChartPie, ChartDoughnut, ChartRadar, ChartBar3D:
		return seriesLabelEmptyOnly
	}
	return nil
}

// 误差线方向白名单。
var errBarDirectionAllowed = map[string]bool{
	"plus": true, "minus": true, "both": true,
}

// 轴位置白名单（axPos val）。
var axisPosAllowed = map[string]bool{
	"b": true, "l": true, "t": true, "r": true,
}

// ---------- Value validators ----------

// ValidateChartData 校验受限图表数据（AddChart 与 SetData 共用）。
//
// 嵌套校验：每个 Series 含 ErrorBars/Trendline 时再走 ValidateErrorBars /
// ValidateTrendline；顶层 DataLabel/Axes 同理。所有失败统一包为
// *ValidationError，根包 wrapper 负责 Annotate 加注解（保留 errors.Is 链）。
func ValidateChartData(cd ChartData, op string) error {
	if cd.Type != ChartBar && cd.Type != ChartLine && cd.Type != ChartPie && cd.Type != ChartDoughnut && cd.Type != ChartArea && cd.Type != ChartRadar && cd.Type != ChartBar3D && cd.Type != ChartScatter && cd.Type != ChartBubble {
		return &ValidationError{Op: op, Message: "unknown chart type", Sentinel: ErrInvalidArgument}
	}
	if strings.ContainsAny(cd.LegendFontFamily, "\x00\r\n") {
		return &ValidationError{Op: op, Message: "invalid LegendFontFamily", Sentinel: ErrInvalidArgument}
	}
	if cd.LegendFontSize < 0 || cd.LegendFontSize > 400 {
		return &ValidationError{Op: op, Message: "LegendFontSize must be in [0,400]", Sentinel: ErrInvalidArgument}
	}
	if cd.LegendFill != nil {
		f := *cd.LegendFill
		if !f.NoFill && !validHexColor(f.Color) {
			return &ValidationError{Op: op, Message: "LegendFill color must be RRGGBB", Sentinel: ErrInvalidArgument}
		}
	}
	if cd.LegendBorder != nil {
		b := *cd.LegendBorder
		if b.Width < 0 {
			return &ValidationError{Op: op, Message: "LegendBorder width must be >= 0", Sentinel: ErrInvalidArgument}
		}
		if !b.NoLine && !validHexColor(b.Color) {
			return &ValidationError{Op: op, Message: "LegendBorder color must be RRGGBB", Sentinel: ErrInvalidArgument}
		}
	}
	if cd.LegendLayout != nil {
		l := *cd.LegendLayout
		if l.X < 0 || l.X > 1 || l.Y < 0 || l.Y > 1 || l.Width <= 0 || l.Width > 1 || l.Height <= 0 || l.Height > 1 {
			return &ValidationError{Op: op, Message: "LegendLayout must be factor 0..1 with positive size", Sentinel: ErrInvalidArgument}
		}
	}
	if err := validateChartTitleRuns(cd.TitleRuns, op); err != nil {
		return err
	}
	if cd.Axes != nil && (cd.Axes.SecondaryValueTitle != "" || cd.Axes.SecondaryCategoryTitle != "") && !cd.SecondaryAxis && !cd.AreaSecondaryAxis && len(cd.SecondaryLineSeries) == 0 && len(cd.SecondaryBarSeries) == 0 {
		return &ValidationError{Op: op, Message: "SecondaryValueTitle requires secondary axis", Sentinel: ErrInvalidArgument}
	}
	for _, i := range cd.LegendHiddenSeries {
		if i < 0 {
			return &ValidationError{Op: op, Message: "LegendHiddenSeries index must be >= 0", Sentinel: ErrInvalidArgument}
		}
	}
	if cd.LegendPosition != "" {
		switch cd.LegendPosition {
		case "b", "tr", "l", "r", "t":
		default:
			return &ValidationError{Op: op, Message: "LegendPosition not in whitelist: " + cd.LegendPosition, Sentinel: ErrInvalidArgument}
		}
	}
	if cd.BarGrouping != "" {
		switch cd.BarGrouping {
		case "clustered", "stacked", "percentStacked":
		default:
			return &ValidationError{Op: op, Message: "BarGrouping not in whitelist: " + cd.BarGrouping, Sentinel: ErrInvalidArgument}
		}
		if cd.Type != ChartBar && cd.Type != ChartBar3D {
			return &ValidationError{Op: op, Message: "BarGrouping requires bar chart", Sentinel: ErrInvalidArgument}
		}
	}
	if len(cd.Categories) == 0 && cd.Type != ChartScatter && cd.Type != ChartBubble {
		return &ValidationError{Op: op, Message: "at least one category is required", Sentinel: ErrInvalidArgument}
	}
	if len(cd.Series) == 0 {
		return &ValidationError{Op: op, Message: "at least one series is required", Sentinel: ErrInvalidArgument}
	}
	for i, ser := range cd.Series {
		if cd.Type == ChartScatter || cd.Type == ChartBubble {
			if len(ser.XValues) == 0 || len(ser.XValues) != len(ser.Values) {
				return &ValidationError{Op: op, Message: fmt.Sprintf("scatter/bubble series %d requires XValues with same length as Values", i), Sentinel: ErrInvalidArgument}
			}
			if cd.Type == ChartBubble && len(ser.BubbleSizes) != len(ser.Values) {
				return &ValidationError{Op: op, Message: fmt.Sprintf("bubble series %d requires BubbleSizes with same length as Values", i), Sentinel: ErrInvalidArgument}
			}
		} else if len(ser.Values) != len(cd.Categories) {
			return &ValidationError{
				Op: op,
				Message: fmt.Sprintf("series %d has %d values, want %d (one per category)",
					i, len(ser.Values), len(cd.Categories)),
				Sentinel: ErrInvalidArgument,
			}
		}
		for j, v := range ser.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return &ValidationError{
					Op:       op,
					Message:  fmt.Sprintf("series %d value %d is not finite", i, j),
					Sentinel: ErrInvalidArgument,
				}
			}
		}
		if cd.Type == ChartPie || cd.Type == ChartDoughnut {
			if ser.ErrorBars != nil {
				return &ValidationError{
					Op: op, Message: "series " + strconv.Itoa(i) + ": pie chart does not support error bars",
					Sentinel: ErrInvalidArgument,
				}
			}
			if ser.Trendline != nil {
				return &ValidationError{
					Op: op, Message: "series " + strconv.Itoa(i) + ": pie chart does not support trendlines",
					Sentinel: ErrInvalidArgument,
				}
			}
		}
		if ser.ErrorBars != nil {
			if err := ValidateErrorBars(*ser.ErrorBars, op); err != nil {
				return annotateChart(err, "series "+strconv.Itoa(i)+".ErrorBars")
			}
		}
		if ser.Trendline != nil {
			if err := ValidateTrendline(*ser.Trendline, op); err != nil {
				return annotateChart(err, "series "+strconv.Itoa(i)+".Trendline")
			}
		}
	}
	if cd.SecondaryAxis && ((cd.Type != ChartBar && cd.Type != ChartArea) || len(cd.LineSeries) == 0) &&
		!(cd.Type == ChartLine && len(cd.SecondaryLineSeries) > 0) {
		return &ValidationError{Op: op, Message: "SecondaryAxis requires bar+line, area+line, or line+line", Sentinel: ErrInvalidArgument}
	}
	if len(cd.SecondaryBarSeries) > 0 {
		if cd.Type != ChartBar {
			return &ValidationError{Op: op, Message: "SecondaryBarSeries requires ChartBar primary", Sentinel: ErrInvalidArgument}
		}
		if len(cd.LineSeries) > 0 || len(cd.AreaSeries) > 0 {
			return &ValidationError{Op: op, Message: "SecondaryBarSeries cannot combine with LineSeries/AreaSeries", Sentinel: ErrInvalidArgument}
		}
		for i, ser := range cd.SecondaryBarSeries {
			if len(ser.Values) != len(cd.Categories) {
				return &ValidationError{Op: op, Message: fmt.Sprintf("secondary bar series %d length mismatch", i), Sentinel: ErrInvalidArgument}
			}
			for j, v := range ser.Values {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return &ValidationError{Op: op, Message: fmt.Sprintf("secondary bar series %d value %d is not finite", i, j), Sentinel: ErrInvalidArgument}
				}
			}
		}
	}
	if len(cd.SecondaryLineSeries) > 0 {
		if cd.Type != ChartLine {
			return &ValidationError{Op: op, Message: "SecondaryLineSeries requires ChartLine primary", Sentinel: ErrInvalidArgument}
		}
		for i, ser := range cd.SecondaryLineSeries {
			if len(ser.Values) != len(cd.Categories) {
				return &ValidationError{Op: op, Message: fmt.Sprintf("secondary line series %d length mismatch", i), Sentinel: ErrInvalidArgument}
			}
			for j, v := range ser.Values {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return &ValidationError{Op: op, Message: fmt.Sprintf("secondary line series %d value %d is not finite", i, j), Sentinel: ErrInvalidArgument}
				}
			}
		}
	}
	if len(cd.LineSeries) > 0 {
		if cd.Type != ChartBar && cd.Type != ChartArea {
			return &ValidationError{Op: op, Message: "LineSeries requires ChartBar or ChartArea primary", Sentinel: ErrInvalidArgument}
		}
		for i, ser := range cd.LineSeries {
			if len(ser.Values) != len(cd.Categories) {
				return &ValidationError{Op: op, Message: fmt.Sprintf("line series %d length mismatch", i), Sentinel: ErrInvalidArgument}
			}
			for j, v := range ser.Values {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return &ValidationError{Op: op, Message: fmt.Sprintf("line series %d value %d is not finite", i, j), Sentinel: ErrInvalidArgument}
				}
			}
		}
	}
	if cd.AreaSecondaryAxis && (cd.Type != ChartBar || len(cd.AreaSeries) == 0) {
		return &ValidationError{Op: op, Message: "AreaSecondaryAxis requires bar+area", Sentinel: ErrInvalidArgument}
	}
	if len(cd.AreaSeries) > 0 {
		if cd.Type != ChartBar {
			return &ValidationError{Op: op, Message: "AreaSeries requires ChartBar primary", Sentinel: ErrInvalidArgument}
		}
		for i, ser := range cd.AreaSeries {
			if len(ser.Values) != len(cd.Categories) {
				return &ValidationError{Op: op, Message: fmt.Sprintf("area series %d length mismatch", i), Sentinel: ErrInvalidArgument}
			}
			for j, v := range ser.Values {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return &ValidationError{Op: op, Message: fmt.Sprintf("area series %d value %d is not finite", i, j), Sentinel: ErrInvalidArgument}
				}
			}
		}
	}
	if cd.DataLabel != nil {
		if err := ValidateDataLabel(*cd.DataLabel, op); err != nil {
			return annotateChart(err, "ChartDataLabel")
		}
	}
	for i, ser := range cd.Series {
		if err := validateSeriesStyle(ser.Style, op, i); err != nil {
			return err
		}
	}
	for _, group := range [][]ChartSeries{cd.LineSeries, cd.AreaSeries, cd.SecondaryLineSeries, cd.SecondaryBarSeries} {
		for i, ser := range group {
			if err := validateSeriesStyle(ser.Style, op, i); err != nil {
				return err
			}
		}
	}
	for i, ser := range cd.Series {
		if err := validateSeriesMarker(ser.Marker, op, i); err != nil {
			return err
		}
	}
	for _, group := range [][]ChartSeries{cd.LineSeries, cd.AreaSeries, cd.SecondaryLineSeries, cd.SecondaryBarSeries} {
		for i, ser := range group {
			if err := validateSeriesMarker(ser.Marker, op, i); err != nil {
				return err
			}
		}
	}
	checkLabel := func(ser ChartSeries, i int, kind string, allowed map[string]bool) error {
		if ser.DataLabel == nil {
			return nil
		}
		if allowed == nil {
			return &ValidationError{Op: op, Message: fmt.Sprintf("%s %d DataLabel is not supported", kind, i), Sentinel: ErrInvalidArgument}
		}
		if err := ValidateDataLabel(*ser.DataLabel, op); err != nil {
			return annotateChart(err, fmt.Sprintf("%s %d DataLabel", kind, i))
		}
		if !allowed[ser.DataLabel.Position] {
			return &ValidationError{Op: op, Message: fmt.Sprintf("%s %d DataLabel position %q is not supported", kind, i, ser.DataLabel.Position), Sentinel: ErrInvalidArgument}
		}
		return nil
	}
	primaryPositions := seriesLabelPositions(cd.Type)
	for i, ser := range cd.Series {
		if err := checkLabel(ser, i, "series", primaryPositions); err != nil {
			return err
		}
	}
	for i, ser := range cd.LineSeries {
		if err := checkLabel(ser, i, "line series", seriesLabelLine); err != nil {
			return err
		}
	}
	for i, ser := range cd.SecondaryLineSeries {
		if err := checkLabel(ser, i, "secondary line series", seriesLabelLine); err != nil {
			return err
		}
	}
	for i, ser := range cd.AreaSeries {
		if err := checkLabel(ser, i, "area series", seriesLabelEmptyOnly); err != nil {
			return err
		}
	}
	for i, ser := range cd.SecondaryBarSeries {
		if err := checkLabel(ser, i, "secondary bar series", seriesLabelLine); err != nil {
			return err
		}
	}
	if cd.Axes != nil {
		if err := ValidateAxisOptions(*cd.Axes, op); err != nil {
			return annotateChart(err, "ChartAxisOptions")
		}
	}
	return nil
}

// annotateChart 给 ValidationError 加上下文注解（不引入 root 依赖）。
//
// 返回新的 *ValidationError，保留 Unwrap 链（errors.Is 仍能命中 inner.Sentinel）。
func annotateChart(inner error, ctx string) error {
	if inner == nil {
		return nil
	}
	if ve, ok := inner.(*ValidationError); ok {
		return &ValidationError{
			Op: ve.Op, Message: ctx + ": " + ve.Message, Sentinel: ve.Sentinel,
		}
	}
	return fmt.Errorf("%s: %w", ctx, inner)
}

var markerSymbols = map[string]bool{
	"": true, "circle": true, "square": true, "diamond": true, "triangle": true,
	"x": true, "star": true, "dot": true, "plus": true, "dash": true, "none": true, "auto": true,
}

func validateSeriesMarker(m *ChartMarker, op string, i int) error {
	if m == nil {
		return nil
	}
	if !markerSymbols[m.Symbol] {
		return &ValidationError{Op: op, Message: fmt.Sprintf("series %d Marker symbol not allowed", i), Sentinel: ErrInvalidArgument}
	}
	if m.Size != 0 && (m.Size < 2 || m.Size > 72) {
		return &ValidationError{Op: op, Message: fmt.Sprintf("series %d Marker size must be 0 or 2..72", i), Sentinel: ErrInvalidArgument}
	}
	if m.LineWidth < 0 {
		return &ValidationError{Op: op, Message: fmt.Sprintf("series %d Marker line width must be >= 0", i), Sentinel: ErrInvalidArgument}
	}
	if err := validateChartColor(m.Fill, op, i, "Marker.Fill"); err != nil {
		return err
	}
	return validateChartColor(m.Line, op, i, "Marker.Line")
}

func validateSeriesStyle(st *ChartSeriesStyle, op string, i int) error {
	if st == nil {
		return nil
	}
	if st.LineWidth < 0 {
		return &ValidationError{Op: op, Message: fmt.Sprintf("series %d Style.LineWidth must be >= 0", i), Sentinel: ErrInvalidArgument}
	}
	if err := validateChartColor(st.Fill, op, i, "Fill"); err != nil {
		return err
	}
	return validateChartColor(st.Line, op, i, "Line")
}

func validateChartColor(c ChartColor, op string, i int, field string) error {
	if c.RGB == "" && c.Scheme == "" {
		return nil
	}
	if c.RGB != "" && c.Scheme != "" {
		return &ValidationError{Op: op, Message: fmt.Sprintf("series %d Style.%s must set either RGB or Scheme", i, field), Sentinel: ErrInvalidArgument}
	}
	if c.RGB != "" && !validHexColor(c.RGB) {
		return &ValidationError{Op: op, Message: fmt.Sprintf("series %d Style.%s RGB must be RRGGBB", i, field), Sentinel: ErrInvalidArgument}
	}
	if c.Scheme != "" && !strIn(c.Scheme, "bg1", "tx1", "bg2", "tx2", "accent1", "accent2", "accent3", "accent4", "accent5", "accent6", "hlink", "folHlink", "phClr") {
		return &ValidationError{Op: op, Message: fmt.Sprintf("series %d Style.%s scheme not allowed", i, field), Sentinel: ErrInvalidArgument}
	}
	return nil
}

// ValidateDataLabel 校验图表级数据标签。
func ValidateDataLabel(d ChartDataLabel, op string) error {
	if !d.Show {
		return nil
	}
	if d.Position != "" && !dataLabelPositionAllowed[d.Position] {
		return &ValidationError{
			Op: op, Message: "ChartDataLabel position not in whitelist: " + d.Position,
			Sentinel: ErrInvalidArgument,
		}
	}
	return nil
}

// ValidateErrorBars 校验单系列误差线。
func ValidateErrorBars(e ChartErrorBars, op string) error {
	switch e.Type {
	case ChartErrFixed:
		if e.Value < 0 || math.IsInf(e.Value, 0) || math.IsNaN(e.Value) {
			return &ValidationError{
				Op: op, Message: "ErrorBars fixed value must be a finite non-negative number",
				Sentinel: ErrInvalidArgument,
			}
		}
	case ChartErrPercentage:
		if e.Value < 0 || e.Value > 1000 || math.IsInf(e.Value, 0) || math.IsNaN(e.Value) {
			return &ValidationError{
				Op: op, Message: "ErrorBars percentage must be in [0,1000]",
				Sentinel: ErrInvalidArgument,
			}
		}
	case ChartErrStandardDeviation, ChartErrStandardError:
		// 无 Value 校验
	default:
		return &ValidationError{
			Op: op, Message: "ErrorBars type out of range", Sentinel: ErrInvalidArgument,
		}
	}
	if e.Direction != "" && !errBarDirectionAllowed[e.Direction] {
		return &ValidationError{
			Op: op, Message: "ErrorBars direction not in whitelist: " + e.Direction,
			Sentinel: ErrInvalidArgument,
		}
	}
	return nil
}

// ValidateTrendline 校验单系列趋势线。
func ValidateTrendline(t ChartTrendline, op string) error {
	switch t.Type {
	case ChartTrendLinear, ChartTrendLogarithmic, ChartTrendExponential,
		ChartTrendPolynomial, ChartTrendPower, ChartTrendMovingAverage:
	default:
		return &ValidationError{
			Op: op, Message: "Trendline type out of range", Sentinel: ErrInvalidArgument,
		}
	}
	if t.Type == ChartTrendPolynomial {
		if t.Order < 2 || t.Order > 6 {
			return &ValidationError{
				Op: op, Message: "Trendline polynomial Order must be in [2,6]",
				Sentinel: ErrInvalidArgument,
			}
		}
	}
	if t.Type == ChartTrendMovingAverage && t.Period < 2 {
		return &ValidationError{
			Op: op, Message: "Trendline movingAverage Period must be >= 2",
			Sentinel: ErrInvalidArgument,
		}
	}
	return nil
}

func validHexColor(s string) bool {
	if len(s) != 6 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func validateChartTitleRuns(runs []ChartTitleRun, op string) error {
	for _, r := range runs {
		if _, err := xmlstore.EscapeText(r.Text); err != nil {
			return &ValidationError{Op: op, Message: "Axes title run: " + err.Error(), Sentinel: ErrInvalidArgument}
		}
		if r.Size < 0 || r.Size > 400 {
			return &ValidationError{Op: op, Message: "Axes title run size must be in [0,400]", Sentinel: ErrInvalidArgument}
		}
		if r.FontFamily != "" {
			if _, err := xmlstore.EscapeAttrValue(r.FontFamily, '"'); err != nil {
				return &ValidationError{Op: op, Message: "Axes title run family: " + err.Error(), Sentinel: ErrInvalidArgument}
			}
		}
		if r.Color != "" && !validHexColor(r.Color) {
			return &ValidationError{Op: op, Message: "Axes title run color must be RRGGBB", Sentinel: ErrInvalidArgument}
		}
		if r.Color != "" && r.SchemeColor != "" {
			return &ValidationError{Op: op, Message: "Axes title run color and scheme are mutually exclusive", Sentinel: ErrInvalidArgument}
		}
		if r.Underline != "" && !strIn(r.Underline, "none", "sng", "dbl", "heavy") {
			return &ValidationError{Op: op, Message: "Axes title run underline not allowed", Sentinel: ErrInvalidArgument}
		}
		if r.Strike != "" && !strIn(r.Strike, "noStrike", "sngStrike", "dblStrike") {
			return &ValidationError{Op: op, Message: "Axes title run strike not allowed", Sentinel: ErrInvalidArgument}
		}
		if r.SchemeColor != "" && !strIn(r.SchemeColor, "bg1", "tx1", "bg2", "tx2", "accent1", "accent2", "accent3", "accent4", "accent5", "accent6", "hlink", "folHlink", "phClr") {
			return &ValidationError{Op: op, Message: "Axes title run scheme color not allowed", Sentinel: ErrInvalidArgument}
		}
	}
	return nil
}

// ValidateAxisOptions 校验轴扩展。
func validateNumberFormat(f string, op string) error {
	if len(f) > 255 {
		return &ValidationError{Op: op, Message: "number format too long", Sentinel: ErrInvalidArgument}
	}
	for _, r := range f {
		if r < 0x20 || r == 0x7f {
			return &ValidationError{Op: op, Message: "number format contains control character", Sentinel: ErrInvalidArgument}
		}
	}
	return nil
}

func validateGridlines(g *ChartGridlines, op string) error {
	if g == nil {
		return nil
	}
	if g.Width < 0 {
		return &ValidationError{Op: op, Message: "gridlines width must be >= 0", Sentinel: ErrInvalidArgument}
	}
	if err := validateChartColor(g.Line, op, 0, "Gridlines.Line"); err != nil {
		return err
	}
	return nil
}

func ValidateAxisOptions(a ChartAxisOptions, op string) error {
	for _, g := range []*ChartGridlines{a.ValueMajorGridlines, a.ValueMinorGridlines, a.CategoryMajorGridlines, a.CategoryMinorGridlines} {
		if err := validateGridlines(g, op); err != nil {
			return err
		}
	}
	for _, f := range []string{a.ValueNumberFormat, a.CategoryNumberFormat, a.SecondaryValueNumberFormat} {
		if err := validateNumberFormat(f, op); err != nil {
			return err
		}
	}
	if a.ValueLogBase < 0 || (a.ValueLogBase != 0 && (a.ValueLogBase < 2 || a.ValueLogBase > 32)) {
		return &ValidationError{
			Op: op, Message: "Axes ValueLogBase must be 0 or in [2,32]",
			Sentinel: ErrInvalidArgument,
		}
	}
	if a.Position != "" && !axisPosAllowed[a.Position] {
		return &ValidationError{
			Op: op, Message: "Axes Position not in whitelist: " + a.Position,
			Sentinel: ErrInvalidArgument,
		}
	}
	if a.Min.Set && a.Max.Set && a.Min.Value > a.Max.Value {
		return &ValidationError{
			Op: op, Message: "Axes Min must be <= Max", Sentinel: ErrInvalidArgument,
		}
	}
	for _, title := range []string{a.CategoryTitle, a.ValueTitle, a.SecondaryValueTitle, a.SecondaryCategoryTitle} {
		if _, err := xmlstore.EscapeText(title); err != nil {
			return &ValidationError{
				Op: op, Message: "Axes title: " + err.Error(), Sentinel: ErrInvalidArgument,
			}
		}
	}
	for _, runs := range [][]ChartTitleRun{a.CategoryTitleRuns, a.ValueTitleRuns, a.SecondaryValueTitleRuns} {
		if err := validateChartTitleRuns(runs, op); err != nil {
			return err
		}
	}
	for _, size := range []int{a.TitleFontSize, a.CategoryTitleFontSize, a.ValueTitleFontSize, a.SecondaryValueTitleFontSize} {
		if size < 0 || size > 400 {
			return &ValidationError{
				Op: op, Message: "Axes title font size must be in [0,400]", Sentinel: ErrInvalidArgument,
			}
		}
	}
	for _, family := range []string{a.TitleFontFamily, a.CategoryTitleFontFamily, a.ValueTitleFontFamily, a.SecondaryValueTitleFontFamily} {
		if _, err := xmlstore.EscapeAttrValue(family, '"'); err != nil {
			return &ValidationError{
				Op: op, Message: "Axes title font family: " + err.Error(), Sentinel: ErrInvalidArgument,
			}
		}
	}
	for _, rot := range []int{a.CategoryTitleRotation, a.ValueTitleRotation, a.SecondaryValueTitleRotation, a.SecondaryCategoryTitleRotation} {
		if rot < -90 || rot > 90 {
			return &ValidationError{
				Op: op, Message: "Axes title rotation must be in [-90,90]", Sentinel: ErrInvalidArgument,
			}
		}
	}
	return nil
}

// ---------- Fragment builders (CHART-02) ----------

func chartMarkerXML(m ChartMarker) (string, error) {
	symbol := m.Symbol
	if symbol == "" {
		symbol = "circle"
	}
	var b strings.Builder
	b.WriteString(`<c:marker><c:symbol val="` + symbol + `"/>`)
	if m.Size > 0 {
		b.WriteString(`<c:size val="` + strconv.Itoa(m.Size) + `"/>`)
	}
	sp, err := chartSeriesStyleXML(ChartSeriesStyle{Fill: m.Fill, Line: m.Line, LineWidth: m.LineWidth})
	if err != nil {
		return "", err
	}
	b.WriteString(sp)
	b.WriteString(`</c:marker>`)
	return b.String(), nil
}

func chartSeriesStyleXML(st ChartSeriesStyle) (string, error) {
	if st.Fill.RGB == "" && st.Fill.Scheme == "" && st.Line.RGB == "" && st.Line.Scheme == "" && st.LineWidth == 0 {
		return "", nil
	}
	var b strings.Builder
	b.WriteString(`<c:spPr>`)
	if st.Fill.RGB != "" || st.Fill.Scheme != "" {
		color, err := chartColorXML(st.Fill)
		if err != nil {
			return "", err
		}
		b.WriteString(`<a:solidFill>` + color + `</a:solidFill>`)
	}
	if st.Line.RGB != "" || st.Line.Scheme != "" || st.LineWidth > 0 {
		b.WriteString(`<a:ln`)
		if st.LineWidth > 0 {
			b.WriteString(` w="` + strconv.FormatInt(st.LineWidth, 10) + `"`)
		}
		b.WriteString(`>`)
		if st.Line.RGB != "" || st.Line.Scheme != "" {
			color, err := chartColorXML(st.Line)
			if err != nil {
				return "", err
			}
			b.WriteString(`<a:solidFill>` + color + `</a:solidFill>`)
		}
		b.WriteString(`</a:ln>`)
	}
	b.WriteString(`</c:spPr>`)
	return b.String(), nil
}

func chartColorXML(c ChartColor) (string, error) {
	if c.RGB != "" {
		return `<a:srgbClr val="` + strings.ToUpper(c.RGB) + `"/>`, nil
	}
	if c.Scheme != "" {
		return `<a:schemeClr val="` + c.Scheme + `"/>`, nil
	}
	return "", &ValidationError{Op: "series style", Message: "empty color", Sentinel: ErrInvalidArgument}
}

// BuildChartDataLabelFragment 构造图表级 c:dLbls。
// Show=false（外层短路）；Position 留空 = 写 <c:dLbls> 但不带 dLblPos。
func BuildChartDataLabelFragment(d ChartDataLabel) (string, error) {
	if !d.Show {
		return "", nil
	}
	frag := `<c:dLbls>`
	if d.Position != "" {
		frag += `<c:dLblPos val="` + d.Position + `"/>`
	}
	frag += `<c:showLegendKey val="0"/><c:showVal val="1"/><c:showCatName val="0"/>` +
		`<c:showSerName val="0"/><c:showPercent val="0"/><c:showBubbleSize val="0"/></c:dLbls>`
	return frag, nil
}

// BuildErrBarsFragment 构造 c:errBars。
// OOXML 序：errDir, errBarType, errValType（cusstdErr 等），val?, plus?, minus?, noEndCap。
// R 档简化：errDir + errBarType + val (Fixed/Percentage) + noEndCap。
func BuildErrBarsFragment(e ChartErrorBars) (string, error) {
	direction := e.Direction
	if direction == "" {
		direction = "both"
	}
	var frag strings.Builder
	frag.WriteString(`<c:errBars>`)
	frag.WriteString(`<c:errDir val="` + direction + `"/>`)
	frag.WriteString(`<c:errBarType val="` + e.Type.String() + `"/>`)
	if e.Type == ChartErrFixed || e.Type == ChartErrPercentage {
		frag.WriteString(`<c:val val="` + ChartNumber(e.Value) + `"/>`)
	}
	if e.NoEndCap {
		frag.WriteString(`<c:noEndCap val="1"/>`)
	}
	frag.WriteString(`</c:errBars>`)
	return frag.String(), nil
}

// BuildTrendlineFragment 构造 c:trendline。
// OOXML 序：name?, spPr?, trendlineType, dispEq?, dispRSqr?, trendlineLbl?, intercept?
func BuildTrendlineFragment(t ChartTrendline) (string, error) {
	var frag strings.Builder
	frag.WriteString(`<c:trendline>`)
	if t.Name != "" {
		esc, err := xmlstore.EscapeText(t.Name)
		if err != nil {
			return "", &ValidationError{
				Op: "trendline", Message: "name: " + err.Error(), Sentinel: ErrInvalidArgument,
			}
		}
		frag.WriteString(`<c:name val="` + esc + `"/>`)
	}
	frag.WriteString(`<c:trendlineType val="` + t.Type.String() + `"/>`)
	if t.DisplayEq {
		frag.WriteString(`<c:dispEq val="1"/>`)
	}
	if t.DisplayRSq {
		frag.WriteString(`<c:dispRSqr val="1"/>`)
	}
	if t.SetIntercept {
		frag.WriteString(`<c:intercept val="` + ChartNumber(t.Intercept) + `"/>`)
	}
	// MovingAverage.period 与 Polynomial.order：OOXML CT_Trendline 不含，
	// R 档简化不写（客户端用默认值）；保留分支为后续 CHART-02 增强预留。
	if t.Type == ChartTrendMovingAverage && t.Period > 0 {
		_ = t.Period
	}
	if t.Type == ChartTrendPolynomial && t.Order > 0 {
		_ = t.Order
	}
	frag.WriteString(`</c:trendline>`)
	return frag.String(), nil
}

func chartNumFmtXML(format string) (string, error) {
	if format == "" {
		return "", nil
	}
	code, err := xmlstore.EscapeAttrValue(format, '"')
	if err != nil {
		return "", &ValidationError{Op: "axis number format", Message: err.Error(), Sentinel: ErrInvalidArgument}
	}
	return `<c:numFmt formatCode="` + code + `" sourceLinked="0"/>`, nil
}

func chartGridlinesXML(tag string, g *ChartGridlines) (string, error) {
	if g == nil {
		return "", nil
	}
	if !g.NoLine && g.Line.RGB == "" && g.Line.Scheme == "" && g.Width == 0 {
		return `<c:` + tag + `/>`, nil
	}
	var b strings.Builder
	b.WriteString(`<c:` + tag + `><c:spPr><a:ln`)
	if g.Width > 0 {
		b.WriteString(` w="` + strconv.FormatInt(g.Width, 10) + `"`)
	}
	b.WriteString(`>`)
	if g.NoLine {
		b.WriteString(`<a:noFill/>`)
	} else if g.Line.RGB != "" || g.Line.Scheme != "" {
		color, err := chartColorXML(g.Line)
		if err != nil {
			return "", err
		}
		b.WriteString(`<a:solidFill>` + color + `</a:solidFill>`)
	}
	b.WriteString(`</a:ln></c:spPr></c:` + tag + `>`)
	return b.String(), nil
}

// BuildCatOrDateAxFragment 构造类别轴（catAx 或 dateAx）。
func BuildCatOrDateAxFragment(a ChartAxisOptions, catAxID, valAxID int) (string, error) {
	tag := "c:catAx"
	if a.CategoryAsDate {
		tag = "c:dateAx"
	}
	axPos := "b"
	if a.Position != "" {
		axPos = a.Position
	}
	size, family := axisTitleStyle(a.TitleFontSize, a.TitleFontFamily, a.CategoryTitleFontSize, a.CategoryTitleFontFamily)
	title, err := buildAxisTitle(a.CategoryTitle, size, family, a.CategoryTitleRotation, a.CategoryTitleRuns)
	if err != nil {
		return "", err
	}
	major, err := chartGridlinesXML("majorGridlines", a.CategoryMajorGridlines)
	if err != nil {
		return "", err
	}
	minor, err := chartGridlinesXML("minorGridlines", a.CategoryMinorGridlines)
	if err != nil {
		return "", err
	}
	numFmt, err := chartNumFmtXML(a.CategoryNumberFormat)
	if err != nil {
		return "", err
	}
	return `<` + tag + `><c:axId val="` + strconv.Itoa(catAxID) + `"/>` +
		`<c:scaling><c:orientation val="minMax"/></c:scaling>` +
		`<c:delete val="0"/><c:axPos val="` + axPos + `"/>` + major + minor + title + numFmt +
		`<c:crossAx val="` + strconv.Itoa(valAxID) + `"/></` + tag + `>`, nil
}

// BuildValAxFragment 构造值轴（valAx）+ logBase/Min/Max + 标题扩展。
func BuildValAxFragment(a ChartAxisOptions, axID, crossAxID int) (string, error) {
	size, family := axisTitleStyle(a.TitleFontSize, a.TitleFontFamily, a.ValueTitleFontSize, a.ValueTitleFontFamily)
	title, err := buildAxisTitle(a.ValueTitle, size, family, a.ValueTitleRotation, a.ValueTitleRuns)
	if err != nil {
		return "", err
	}
	var frag strings.Builder
	frag.WriteString(`<c:valAx><c:axId val="` + strconv.Itoa(axID) + `"/>`)
	frag.WriteString(`<c:scaling>`)
	if a.ValueLogBase != 0 {
		frag.WriteString(`<c:logBase val="` + strconv.Itoa(a.ValueLogBase) + `"/>`)
	}
	frag.WriteString(`<c:orientation val="minMax"/>`)
	frag.WriteString(`</c:scaling>`)
	axPos := "l"
	if a.Position != "" {
		axPos = a.Position
	}
	major, err := chartGridlinesXML("majorGridlines", a.ValueMajorGridlines)
	if err != nil {
		return "", err
	}
	minor, err := chartGridlinesXML("minorGridlines", a.ValueMinorGridlines)
	if err != nil {
		return "", err
	}
	numFmt, err := chartNumFmtXML(a.ValueNumberFormat)
	if err != nil {
		return "", err
	}
	frag.WriteString(`<c:delete val="0"/><c:axPos val="` + axPos + `"/>` + major + minor + title + numFmt)
	if a.Min.Set {
		frag.WriteString(`<c:min val="` + ChartNumber(a.Min.Value) + `"/>`)
	}
	if a.Max.Set {
		frag.WriteString(`<c:max val="` + ChartNumber(a.Max.Value) + `"/>`)
	}
	frag.WriteString(`<c:crossAx val="` + strconv.Itoa(crossAxID) + `"/>`)
	frag.WriteString(`</c:valAx>`)
	return frag.String(), nil
}

func axisTitleStyle(sharedSize int, sharedFamily string, ownSize int, ownFamily string) (int, string) {
	size, family := sharedSize, sharedFamily
	if ownSize > 0 {
		size = ownSize
	}
	if ownFamily != "" {
		family = ownFamily
	}
	return size, family
}

func buildAxisTitle(text string, fontSize int, fontFamily string, rotation int, runs []ChartTitleRun) (string, error) {
	if len(runs) == 0 && text == "" {
		return "", nil
	}
	esc, err := xmlstore.EscapeText(text)
	if err != nil {
		return "", &ValidationError{
			Op: "axis title", Message: err.Error(), Sentinel: ErrInvalidArgument,
		}
	}
	if rotation < -90 || rotation > 90 {
		return "", &ValidationError{
			Op: "axis title", Message: "rotation must be in [-90,90]", Sentinel: ErrInvalidArgument,
		}
	}
	bodyPr := `<a:bodyPr`
	if rotation != 0 {
		bodyPr += ` rot="` + strconv.Itoa(rotation*60000) + `"`
	}
	bodyPr += `/>`
	if len(runs) > 0 {
		var rs strings.Builder
		for _, r := range runs {
			esc, err := xmlstore.EscapeText(r.Text)
			if err != nil {
				return "", &ValidationError{Op: "axis title", Message: err.Error(), Sentinel: ErrInvalidArgument}
			}
			rs.WriteString(`<a:r><a:rPr lang="en-US"`)
			if r.Bold {
				rs.WriteString(` b="1"`)
			}
			if r.Italic {
				rs.WriteString(` i="1"`)
			}
			if r.Underline != "" {
				rs.WriteString(` u="` + r.Underline + `"`)
			}
			if r.Strike != "" {
				rs.WriteString(` strike="` + r.Strike + `"`)
			}
			if r.Size > 0 {
				rs.WriteString(` sz="` + strconv.Itoa(r.Size*100) + `"`)
			}
			if r.FontFamily != "" || r.Color != "" || r.SchemeColor != "" {
				rs.WriteString(`>`)
				if r.Color != "" {
					rs.WriteString(`<a:solidFill><a:srgbClr val="` + strings.ToUpper(r.Color) + `"/></a:solidFill>`)
				} else if r.SchemeColor != "" {
					rs.WriteString(`<a:solidFill><a:schemeClr val="` + r.SchemeColor + `"/></a:solidFill>`)
				}
				if r.FontFamily != "" {
					face, err := xmlstore.EscapeAttrValue(r.FontFamily, '"')
					if err != nil {
						return "", &ValidationError{Op: "axis title", Message: err.Error(), Sentinel: ErrInvalidArgument}
					}
					rs.WriteString(`<a:latin typeface="` + face + `"/>`)
				}
				rs.WriteString(`</a:rPr>`)
			} else {
				rs.WriteString(`/>`)
			}
			rs.WriteString(`<a:t>` + esc + `</a:t></a:r>`)
		}
		return `<c:title><c:tx><c:rich>` + bodyPr + `<a:lstStyle/><a:p>` + rs.String() + `</a:p></c:rich></c:tx><c:overlay val="0"/></c:title>`, nil
	}
	rPr := `<a:rPr lang="en-US"`
	if fontSize > 0 {
		rPr += ` sz="` + strconv.Itoa(fontSize*100) + `"`
	}
	if fontFamily != "" {
		face, err := xmlstore.EscapeAttrValue(fontFamily, '"')
		if err != nil {
			return "", &ValidationError{
				Op: "axis title", Message: err.Error(), Sentinel: ErrInvalidArgument,
			}
		}
		rPr += `><a:latin typeface="` + face + `"/></a:rPr>`
	} else {
		rPr += `/>`
	}
	return `<c:title><c:tx><c:rich>` + bodyPr + `<a:lstStyle/><a:p><a:r>` +
		rPr + `<a:t>` + esc + `</a:t></a:r></a:p></c:rich></c:tx><c:overlay val="0"/></c:title>`, nil
}
