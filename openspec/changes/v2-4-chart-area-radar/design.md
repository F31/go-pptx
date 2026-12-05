## Context

面积/雷达与折线共用 categories+series+axes；`ChartType` iota 末尾可追加。现有 build switch、ChartTypeFromPlot、Canonical 都按 plot 名分支。

## Decisions

1. 在 `ChartDoughnut` 后追加 `ChartArea`、`ChartRadar`，保持既有值不变。
2. `String` = area/radar；`PlotElement` = areaChart/radarChart。
3. 构建 `areaChart`：`grouping=standard`、`varyColors=0`、series、axes；`radarChart`：`radarStyle=marker`、`varyColors=0`、series、axes。
4. Canonical 允许 `areaChart` 的 grouping/varyColors/dLbls，`radarChart` 的 radarStyle/varyColors/dLbls；两者都要求 1 个 cat/date 轴 + 1 个 val 轴。
5. 不做组合图/堆叠/百分比/3D/散点/气泡。

## Non-goals

组合图、堆叠/百分比、雷达填充样式、3D/散点/气泡、OLE/SmartArt。
