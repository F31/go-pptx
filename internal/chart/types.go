// Package chart 承载 go-pptx chart 系列的纯实现抽取（ADR-017）。
//
// 本文件包含第二批值对象定义：11 个公共类型（4 个 chart.go + 7 个 chartadv.go）。
//
// 依赖图（按 ADR-014 / ADR-016）：
//
//	internal/chart  → internal/xmlstore (后续批次)
//	root pptx       → internal/chart (type alias 形式引用所有值对象)
//
// 本包绝不反向 import 根包；值对象定义全部以"无依赖"形态出现。
package chart

// =============== 值对象（type alias move 源） ===============

import "fmt"

// ChartType 是受限图表类型（柱/折/饼/圆环/面积/雷达/3D 柱/散点/气泡）。
type ChartType int

const (
	// ChartBar 是簇状柱状图（barDir=col，单值轴）。
	ChartBar ChartType = iota
	// ChartLine 是折线图（标准分组，无平滑）。
	ChartLine
	// ChartPie 是饼图。
	ChartPie
	// ChartDoughnut 是圆环图。
	ChartDoughnut
	// ChartArea 是面积图（standard 分组）。
	ChartArea
	// ChartRadar 是雷达图（marker 样式）。
	ChartRadar
	// ChartBar3D 是 3D 柱状图。
	ChartBar3D
	// ChartScatter 是散点图（数值 X/Y）。
	ChartScatter
	// ChartBubble 是气泡图（X/Y/size）。
	ChartBubble
)

// String 返回类型的语义字符串（PowerPoint plotElement 与 JSON 序列化共用）。
func (t ChartType) String() string {
	switch t {
	case ChartBar:
		return "bar"
	case ChartLine:
		return "line"
	case ChartPie:
		return "pie"
	case ChartDoughnut:
		return "doughnut"
	case ChartArea:
		return "area"
	case ChartRadar:
		return "radar"
	case ChartBar3D:
		return "bar3D"
	case ChartScatter:
		return "scatter"
	case ChartBubble:
		return "bubble"
	}
	return fmt.Sprintf("ChartType(%d)", int(t))
}

// PlotElement 返回类型对应的 c: 图表组元素名（barChart / lineChart / pieChart）。
//
// 公开名以满足包外访问；root 包通过 type alias 引用本类型。
func (t ChartType) PlotElement() string {
	switch t {
	case ChartBar:
		return "barChart"
	case ChartLine:
		return "lineChart"
	case ChartPie:
		return "pieChart"
	case ChartDoughnut:
		return "doughnutChart"
	case ChartArea:
		return "areaChart"
	case ChartRadar:
		return "radarChart"
	case ChartBar3D:
		return "bar3DChart"
	case ChartScatter:
		return "scatterChart"
	case ChartBubble:
		return "bubbleChart"
	}
	return ""
}

// ChartSpec 描述新增图表（单位：EMU）。Width/Height 必需（>0）。
//
//   - X/Y 是页面左上角的 EMU 偏移；
//   - Width/Height 是图表区域尺寸（EMU）；
//   - Title/DataLabel/Axes 是图表级可选扩展；
//   - Series 内 ErrorBars/Trendline 由各 ChartSeries 自身携带，按 OOXML 序
//     排在 c:tx 与 c:cat 之间。
type ChartSpec struct {
	Type       ChartType
	Title      string
	TitleRuns  []ChartTitleRun
	Categories []string
	Series     []ChartSeries
	X, Y       int64
	Width      int64
	Height     int64
	DataLabel  *ChartDataLabel   // CHART-02：可选图表级数据标签
	Axes       *ChartAxisOptions // CHART-02：可选轴扩展
	// LineSeries 是 bar/area 主图上的折线叠加层（组合图）；为空时行为不变。
	LineSeries []ChartSeries
	// SecondaryAxis 让折线叠加层使用次坐标轴（bar+line / area+line）。
	SecondaryAxis bool
	// AreaSeries 是 bar 主图上的面积叠加层（可与 LineSeries 共存）。
	AreaSeries []ChartSeries
	// SecondaryLineSeries 是 line 图上的次坐标轴折线层。
	SecondaryLineSeries []ChartSeries
	// SecondaryBarSeries 是 bar 图上的次坐标轴柱层。
	SecondaryBarSeries []ChartSeries
	// BarGrouping 是柱状图分组：空/clustered/stacked/percentStacked。
	BarGrouping string
	// LegendPosition 是图例位置：空/b/tr/l/r/t。
	LegendPosition string
	// LegendHiddenSeries 是要隐藏图例项的系列索引。
	LegendHiddenSeries []int
	// LegendFontSize 是图例字号（pt，0=默认）。
	LegendFontSize int
	// LegendOverlay 控制图例是否覆盖绘图区。
	LegendOverlay bool
	// LegendFontFamily 是图例字体族（空=默认）。
	LegendFontFamily string
	// LegendLayout 是图例手工布局（nil=自动）。
	LegendLayout *ChartLegendLayout
	// LegendBorder 是图例边框（nil=默认）。
	LegendBorder *ChartLegendBorder
	// LegendFill 是图例背景填充（nil=默认）。
	LegendFill *ChartLegendFill
	// AreaSecondaryAxis 让面积叠加层使用次坐标轴（仅 bar+area）。
	AreaSecondaryAxis bool
}

// ChartSeries 是一个数据系列（名称 + 与类别等长的数值）。
type ChartSeries struct {
	// Name 是系列名（显示于图例与工作簿行 1）。
	Name string
	// Values 是数值（长度必须等于类别数；散点图为 Y 值）。
	Values []float64
	// XValues 是散点/气泡图的 X 值（要求与 Values 等长）。
	XValues []float64
	// BubbleSizes 是气泡图的大小值（要求与 Values 等长）。
	BubbleSizes []float64
	// ErrorBars：可选系列级误差线（CHART-02，CHART-01 不暴露）。
	ErrorBars *ChartErrorBars
	// Trendline：可选系列级趋势线（CHART-02，CHART-01 不暴露）。
	Trendline *ChartTrendline
	// DataLabel：可选系列级数据标签（c:dLbls）。
	// 位置按图表类型限制，详见 ValidateChartData。
	DataLabel *ChartDataLabel
	// Style：可选系列级纯色填充/线条（c:spPr）。
	Style *ChartSeriesStyle
	// Marker：可选折线/散点/气泡系列标记（c:marker）。
	Marker *ChartMarker
}

// Stable: ChartColor 是图表内纯色（RGB 或主题色二选一）。
type ChartColor struct {
	RGB    string
	Scheme string
}

// Stable: ChartMarker 描述系列标记（symbol/size/纯色填充/线条）。
type ChartMarker struct {
	// Symbol 为空时默认 circle；支持 circle/square/diamond/triangle/x/star/dot/plus/dash/none/auto。
	Symbol string
	// Size 为标记大小（2..72）；0 表示省略。
	Size      int
	Fill      ChartColor
	Line      ChartColor
	LineWidth int64
}

// Stable: ChartSeriesStyle 描述系列级 c:spPr 的纯色填充/线条。
type ChartSeriesStyle struct {
	// Fill 非空时写 a:solidFill；RGB 与 Scheme 二选一。
	Fill ChartColor
	// Line 非空时在 a:ln 内写 a:solidFill。
	Line ChartColor
	// LineWidth >0 时写 a:ln@w（EMU）。
	LineWidth int64
}

// ChartData 是图表数据的读写快照：Data() 的返回值与 SetData 的入参。
//
// 扩展字段（CHART-02）随读回的 Data()/SetData 往返：每条 Series 含指针
// ErrorBars/Trendline，未设时为 nil；顶层 DataLabel/Axes 同理。
type ChartData struct {
	Type       ChartType
	Title      string
	TitleRuns  []ChartTitleRun
	Categories []string
	Series     []ChartSeries
	DataLabel  *ChartDataLabel
	Axes       *ChartAxisOptions
	// LineSeries 是 bar/area 主图上的折线叠加层（组合图）。
	LineSeries []ChartSeries
	// SecondaryAxis 表示折线叠加层使用次坐标轴。
	SecondaryAxis bool
	// AreaSeries 是 bar 主图上的面积叠加层。
	AreaSeries []ChartSeries
	// SecondaryLineSeries 是 line 图上的次坐标轴折线层。
	SecondaryLineSeries []ChartSeries
	// SecondaryBarSeries 是 bar 图上的次坐标轴柱层。
	SecondaryBarSeries []ChartSeries
	// BarGrouping 是柱状图分组方式。
	BarGrouping string
	// LegendPosition 是图例位置。
	LegendPosition string
	// LegendHiddenSeries 是要隐藏图例项的系列索引。
	LegendHiddenSeries []int
	// LegendFontSize 是图例字号（pt，0=默认）。
	LegendFontSize int
	// LegendOverlay 控制图例是否覆盖绘图区。
	LegendOverlay bool
	// LegendFontFamily 是图例字体族（空=默认）。
	LegendFontFamily string
	// LegendLayout 是图例手工布局（nil=自动）。
	LegendLayout *ChartLegendLayout
	// LegendBorder 是图例边框（nil=默认）。
	LegendBorder *ChartLegendBorder
	// LegendFill 是图例背景填充（nil=默认）。
	LegendFill *ChartLegendFill
	// AreaSecondaryAxis 表示面积叠加层使用次坐标轴。
	AreaSecondaryAxis bool
}

// ChartLegendLayout 是图例手工布局（归一化 0..1）。
type ChartLegendLayout struct {
	X, Y          float64
	Width, Height float64
}

// ChartLegendBorder 是图例边框（EMU + RRGGBB）。
type ChartLegendBorder struct {
	NoLine bool
	Width  int64
	Color  string
}

// ChartLegendFill 是图例背景填充（RRGGBB）。
type ChartLegendFill struct {
	NoFill bool
	Color  string
}

// ChartDataLabel 描述图表级数据标签 c:dLbls（R 档）。Show=false 即不
// 写（PowerPoint 默认隐藏）；Show=true 写 <c:dLbls>；Position ∈ 白
// 名单 ctr / inr / inb / outT / outB / outL / outR / t / b / l / r。
type ChartDataLabel struct {
	Show     bool
	Position string // 留空 = PowerPoint 默认；不允许白名单外值
}

// ChartErrorType 枚举 c:errBars 合法 errBarType 值。
type ChartErrorType int

const (
	// ChartErrStandardDeviation 对应 c:errBarType val="stdDev"。
	ChartErrStandardDeviation ChartErrorType = iota
	// ChartErrStandardError 对应 c:errBarType val="stdErr"。
	ChartErrStandardError
	// ChartErrFixed 对应 c:errBarType val="fixed" + val=Value。
	ChartErrFixed
	// ChartErrPercentage 对应 c:errBarType val="percentage" + val=Value。
	ChartErrPercentage
)

// String 返回 errBarType val 字符串。
func (e ChartErrorType) String() string {
	switch e {
	case ChartErrStandardDeviation:
		return "stdDev"
	case ChartErrStandardError:
		return "stdErr"
	case ChartErrFixed:
		return "fixed"
	case ChartErrPercentage:
		return "percentage"
	}
	return ""
}

// ChartErrorBars 描述单个系列的误差线 c:errBars（R 档白名单）。
// Pie 图不支持误差线（生成时静默跳过该字段，写入读取完整性见测试）。
type ChartErrorBars struct {
	Type      ChartErrorType // 必填，固定四值之一
	Value     float64        // Fixed/Percentage 时使用；stdDev/stdErr 忽略
	Direction string         // plus / minus / both（白名单）
	NoEndCap  bool           // <c:noEndCap val="1"/>
}

// ChartTrendType 枚举 c:trendline 合法 trendlineType 值。
type ChartTrendType int

const (
	ChartTrendLinear ChartTrendType = iota
	ChartTrendLogarithmic
	ChartTrendExponential
	ChartTrendPolynomial
	ChartTrendPower
	ChartTrendMovingAverage
)

// String 返回 trendlineType val 字符串。
func (t ChartTrendType) String() string {
	switch t {
	case ChartTrendLinear:
		return "linear"
	case ChartTrendLogarithmic:
		return "log"
	case ChartTrendExponential:
		return "exp"
	case ChartTrendPolynomial:
		return "poly"
	case ChartTrendPower:
		return "power"
	case ChartTrendMovingAverage:
		return "movingAvg"
	}
	return ""
}

// ChartTrendline 描述单个系列的趋line c:trendline。
//   - Polynomial.Order ∈ [2,6]；
//   - MovingAverage.Period ≥2；其余类型忽略；
//   - SetIntercept=true 即写 <c:intercept val="Intercept"/>（exp/poly/
//     power/linear 等可强制截距为某值）；
//   - Name 为趋势线名称，空 = PowerPoint 默认 "Linear (Series n)"。
type ChartTrendline struct {
	Type         ChartTrendType // 必填
	Period       int            // movingAvg 用，≥2
	Order        int            // poly 用，∈[2,6]
	DisplayEq    bool           // dispEq
	DisplayRSq   bool           // dispRSqr
	Name         string         // trendline 名称
	Intercept    float64        // 强制截距
	SetIntercept bool           // true 时写 Intercept
}

// Stable: ChartGridlines 描述主/次网格线（c:majorGridlines/c:minorGridlines）。
type ChartGridlines struct {
	// Line 为空且 Width=0 时写空网格线节点，使用客户端默认样式。
	Line  ChartColor
	Width int64
	// NoLine 为 true 时写 a:noFill，隐藏网格线。
	NoLine bool
}

// ChartAxisOptions 描述轴扩展（R 档）。零值 = 不写任何扩展（向后兼容
// CHART-01 默认 catAx+valAx）。
//
//   - CategoryAsDate=true → 图表组末以 <c:dateAx> 替代 <c:catAx>（要求
//     类别为可解析日期字符串；语义误用由客户端判定）。
//   - ValueLogBase=0 → 不写；∈ [2,32] → 在 <c:valAx>/<c:scaling> 中追加
//     <c:logBase val="n"/>，实现对数轴。
//   - Min/Max 为值轴上下界（Set=true 时写 <c:min>/<c:max>）。
//   - Position 允许显式指定 axPos val（b/l/t/r）：空 = 由类型决定默认。
//
// 注意：Min/Max 字段引用根包 Optional[T]，由根包负责提供；internal/chart
// 本身不依赖根包，Optional[T] 的导入见 internal/chart/optional.go。
type ChartAxisOptions struct {
	CategoryAsDate bool
	ValueLogBase   int
	Min, Max       Optional[float64]
	Position       string // b / l / t / r，空保留默认
	// ValueMajorGridlines / ValueMinorGridlines 作用于值轴；散点/气泡图的
	// X/Y 值轴都会使用 ValueMajorGridlines。
	ValueMajorGridlines *ChartGridlines
	ValueMinorGridlines *ChartGridlines
	// CategoryMajorGridlines / CategoryMinorGridlines 作用于类别轴。
	CategoryMajorGridlines *ChartGridlines
	CategoryMinorGridlines *ChartGridlines
	// CategoryTitle 是类别轴标题；散点/气泡图复用于 X 轴。
	CategoryTitle string
	// ValueTitle 是值轴标题；散点/气泡图用于 Y 轴。
	ValueTitle string
	// TitleFontSize 是轴标题字号（pt，0=默认）。
	TitleFontSize int
	// TitleFontFamily 是轴标题字体族（空=默认）。
	TitleFontFamily string
	// CategoryTitleRotation 是类别轴标题旋转角度（-90..90）。
	CategoryTitleRotation int
	// ValueTitleRotation 是值轴标题旋转角度（-90..90）。
	ValueTitleRotation int
	// ValueNumberFormat 是值轴格式码（如 "0.0%"）；空=客户端默认。
	ValueNumberFormat string
	// CategoryNumberFormat 是类别轴/散点 X 轴格式码；空=默认。
	CategoryNumberFormat string
	// SecondaryValueNumberFormat 是次值轴格式码；空=沿用 ValueNumberFormat。
	SecondaryValueNumberFormat string
	// SecondaryValueTitle 是次值轴标题（仅次坐标轴）。
	SecondaryValueTitle string
	// SecondaryValueTitleRotation 是次值轴标题旋转角度（-90..90）。
	SecondaryValueTitleRotation int
	// SecondaryCategoryTitle 是次类别轴标题；非空时显示次类别轴。
	SecondaryCategoryTitle string
	// SecondaryCategoryTitleRotation 是次类别轴标题旋转角度（-90..90）。
	SecondaryCategoryTitleRotation int
	// CategoryTitleFontSize / ValueTitleFontSize / SecondaryValueTitleFontSize
	// 覆盖对应轴的字号；0 回退到 TitleFontSize。
	CategoryTitleFontSize       int
	ValueTitleFontSize          int
	SecondaryValueTitleFontSize int
	// 对应轴的字体族；空回退到 TitleFontFamily。
	CategoryTitleFontFamily       string
	ValueTitleFontFamily          string
	SecondaryValueTitleFontFamily string
	// CategoryTitleRuns / ValueTitleRuns / SecondaryValueTitleRuns 为富文本 runs；
	// 非空时优先于对应纯文本标题。
	CategoryTitleRuns       []ChartTitleRun
	ValueTitleRuns          []ChartTitleRun
	SecondaryValueTitleRuns []ChartTitleRun
}

// ChartTitleRun 是轴标题富文本的一个 run。
type ChartTitleRun struct {
	Text        string
	Bold        bool
	Italic      bool
	Size        int
	FontFamily  string
	Color       string
	Underline   string
	Strike      string
	SchemeColor string
}

// =============== Workbook Adapter (私有类型) ===============

// ChartDataBook 是传递给工作簿适配器的数据快照。
//
// 稳定性档位由根包的同名 type alias 声明（根包 chartbook.go 上的
// `// Experimental:` 段）——internal 侧不再重复标记，避免被公共 API
// 表面统计（freeze list 的 grep 口径）二次计入。
// 1.0 内可能新增字段（多 sheet / 公式 / 数据透视等）。当前形态适配
// DefaultWorkbookBuilder 的最小 xlsx 输出；ChartSeries 数组内的顺序与
// Categories 对应关系视为 v1.0 契约的一部分。
//
// ADR-017 第三批：定义在 internal/chart；根包用同名 type alias 引用，
// 保证 DefaultWorkbookBuilder.Build(book ChartDataBook) 公共 API 表面零变化。
type ChartDataBook struct {
	// SheetName 是数据工作表名（默认 "Sheet1"）；空串按默认处理。
	SheetName string
	// Categories 是类别标签（A 列，行 2..n+1）。
	Categories []string
	// Series 是数据系列（行 1 系列名，行 2..n+1 数值）。
	Series []ChartSeries
}
