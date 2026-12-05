# ADR-090: 系列级数据标签

## 状态

已接受（2026-12-05，v2.4.3 开发中）。

## 决策

1. `ChartSeries` 追加 `DataLabel *ChartDataLabel`。
2. 写 `c:ser/c:dLbls`，位置在 `c:tx` 后、`c:trendline` 前。
3. 读侧解析回 `ChartSeries.DataLabel`。
4. 主系列支持 bar/area/pie/doughnut/radar/bar3D/line。
5. `LineSeries` 与 `SecondaryLineSeries` 也可写系列标签；`AreaSeries` / `SecondaryBarSeries` 暂不支持。
6. 位置仅支持空或 `ctr`：PowerPoint 对 bar 的 `outB` 等位置会拒收整包。
7. 图表级 `DataLabel` 行为不变。

## 后果

- 正向：柱/面积/饼/环/雷达/3D 柱/折线可写系列级标签。
- 限制：面积 overlay / 次轴柱 overlay 标签未实现；系列标签位置首版只支持 `ctr`。
