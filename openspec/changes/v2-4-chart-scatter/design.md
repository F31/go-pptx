## Context

散点图与分类图共享 series/工作簿，但使用 `c:xVal`/`c:yVal` 和两个 `c:valAx`；现有 ChartData 只有 Categories+Values。

## Decisions

1. `ChartSeries.XValues []float64`；散点图要求 len(XValues)==len(Values)，Categories 可空。
2. `ChartScatter` 的 build 写 `scatterStyle=lineMarker`、`xVal`/`yVal` numRef，使用两个 valAx（catAxID 作 X 轴 ID、valAxID 作 Y 轴 ID）。
3. 工作簿 A 列：有 XValues 时写数值 X，否则写 Categories（保持非散点字节不变）。
4. Parse 从 `xVal`/`yVal` 读 XValues/Values；Canonical 对 scatter 要求两个 valAx、无 catAx/dateAx，系列允许 xVal/yVal。
5. 误差线/趋势线沿用现有校验；不做气泡/组合/3D 散点。

## Non-goals

气泡图、组合图、3D 散点、平滑线配置、OLE/SmartArt。
