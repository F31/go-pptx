## Context

`c:dLbls` 可出现在图表组或 `c:ser` 内；PowerPoint 对位置和系列类型有客户端限制。

## Decisions

1. 复用 `BuildChartDataLabelFragment`。
2. 写在 `c:tx` 后、`c:trendline` 前。
3. 读侧复用 `ParseChartDLbls`。
4. 主系列与全部常见 overlay 支持；位置按类型白名单。
5. bar/line 空或 `ctr`；area/pie/doughnut/radar/bar3D/area overlay 仅空。

## Non-goals

折线系列标签、按点标签、各图表类型完整 dLblPos 矩阵。
