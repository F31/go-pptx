## Context

`ChartType` 的 iota 末尾可安全追加新类型；build/parse/canonical 都按 plot 元素名分支。圆环图数据形状与饼图相同，只是 plot 元素和 `holeSize` 不同。

## Decisions

1. 在 `ChartPie` 后追加 `ChartDoughnut`，保持既有常量值不变。
2. `PlotElement` 返回 `doughnutChart`；`ChartTypeFromPlot` 反向识别。
3. 构建复用 `writeSer`，写 `varyColors=1`、`firstSliceAng=0`、`holeSize=50`，不写轴。
4. 校验/Canonical 将 doughnut 与 pie 同组：无轴、无误差线/趋势线；允许 `holeSize` 子元素。
5. holeSize 本轮固定 50，不新增字段；后续需要再追加 `ChartSpec` 字段。

## Non-goals

面积图/雷达图/组合图、每图表 holeSize、OLE/SmartArt。
