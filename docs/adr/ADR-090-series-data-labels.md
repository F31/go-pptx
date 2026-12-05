# ADR-090: 系列级数据标签

## 状态

已接受（2026-12-05，v2.4.3 开发中）。

## 决策

1. `ChartSeries` 追加 `DataLabel *ChartDataLabel`。
2. 写 `c:ser/c:dLbls`，位置在 `c:tx` 后、`c:trendline` 前。
3. 读侧解析回 `ChartSeries.DataLabel`。
4. 主系列支持 bar/area/pie/doughnut/radar/bar3D/line。
5. `LineSeries` / `SecondaryLineSeries` / `AreaSeries` / `SecondaryBarSeries` 也可写系列标签。
6. 位置按类型收紧：
   - bar / line / line overlay / secondary bar overlay：空或 `ctr`；
   - area / pie / doughnut / radar / bar3D / area overlay：仅空。
   PowerPoint 对不适用位置会拒收整包（如 bar `outB`、area `ctr`、pie/radar/bar3D `ctr`）。
7. 图表级 `DataLabel` 行为不变。

## 后果

- 正向：主系列与全部常见 overlay 均可写系列级标签（按类型限定位置）。
- 限制：位置未按客户端做全矩阵；非 bar/line 目前只支持默认位置。
