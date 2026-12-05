package pptx

// ChartDataFromSpec 将新增图表配置转换为 ChartData（忽略 X/Y/Width/Height）。
// 切片会复制；嵌套指针/结构体按原值共享。
func ChartDataFromSpec(spec ChartSpec) ChartData {
	return ChartData{
		Type:                spec.Type,
		Title:               spec.Title,
		TitleRuns:           append([]ChartTitleRun(nil), spec.TitleRuns...),
		Categories:          append([]string(nil), spec.Categories...),
		Series:              cloneChartSeries(spec.Series),
		DataLabel:           spec.DataLabel,
		Axes:                spec.Axes,
		LineSeries:          cloneChartSeries(spec.LineSeries),
		SecondaryAxis:       spec.SecondaryAxis,
		AreaSeries:          cloneChartSeries(spec.AreaSeries),
		SecondaryLineSeries: cloneChartSeries(spec.SecondaryLineSeries),
		SecondaryBarSeries:  cloneChartSeries(spec.SecondaryBarSeries),
		BarGrouping:         spec.BarGrouping,
		LegendPosition:      spec.LegendPosition,
		LegendHiddenSeries:  append([]int(nil), spec.LegendHiddenSeries...),
		LegendFontSize:      spec.LegendFontSize,
		LegendOverlay:       spec.LegendOverlay,
		LegendFontFamily:    spec.LegendFontFamily,
		LegendLayout:        spec.LegendLayout,
		LegendBorder:        spec.LegendBorder,
		LegendFill:          spec.LegendFill,
		AreaSecondaryAxis:   spec.AreaSecondaryAxis,
	}
}

// ChartSpecFromData 将 ChartData 转换为新增图表配置，并设置页面几何。
// 切片会复制；嵌套指针/结构体按原值共享。
func ChartSpecFromData(data ChartData, x, y, width, height int64) ChartSpec {
	return ChartSpec{
		Type:                data.Type,
		Title:               data.Title,
		TitleRuns:           append([]ChartTitleRun(nil), data.TitleRuns...),
		Categories:          append([]string(nil), data.Categories...),
		Series:              cloneChartSeries(data.Series),
		X:                   x,
		Y:                   y,
		Width:               width,
		Height:              height,
		DataLabel:           data.DataLabel,
		Axes:                data.Axes,
		LineSeries:          cloneChartSeries(data.LineSeries),
		SecondaryAxis:       data.SecondaryAxis,
		AreaSeries:          cloneChartSeries(data.AreaSeries),
		SecondaryLineSeries: cloneChartSeries(data.SecondaryLineSeries),
		SecondaryBarSeries:  cloneChartSeries(data.SecondaryBarSeries),
		BarGrouping:         data.BarGrouping,
		LegendPosition:      data.LegendPosition,
		LegendHiddenSeries:  append([]int(nil), data.LegendHiddenSeries...),
		LegendFontSize:      data.LegendFontSize,
		LegendOverlay:       data.LegendOverlay,
		LegendFontFamily:    data.LegendFontFamily,
		LegendLayout:        data.LegendLayout,
		LegendBorder:        data.LegendBorder,
		LegendFill:          data.LegendFill,
		AreaSecondaryAxis:   data.AreaSecondaryAxis,
	}
}

func cloneChartSeries(in []ChartSeries) []ChartSeries {
	if in == nil {
		return nil
	}
	out := make([]ChartSeries, len(in))
	copy(out, in)
	for i := range out {
		out[i].Values = append([]float64(nil), in[i].Values...)
		out[i].XValues = append([]float64(nil), in[i].XValues...)
		out[i].BubbleSizes = append([]float64(nil), in[i].BubbleSizes...)
		if in[i].Style != nil {
			st := *in[i].Style
			out[i].Style = &st
		}
		if in[i].Marker != nil {
			m := *in[i].Marker
			out[i].Marker = &m
		}
		if in[i].DataLabel != nil {
			dl := *in[i].DataLabel
			out[i].DataLabel = &dl
		}
	}
	return out
}
