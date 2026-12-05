# ADR-077: 柱状图次坐标轴系列

## 状态

已接受（2026-12-05，v2.4 第四十一批）。

## 决策

1. `SecondaryBarSeries` 仅允许 ChartBar，且不能与 LineSeries/AreaSeries 同时使用。
2. 主层 catAx/valAx；次层第二个 barChart 用 catAx+2/valAx+2。
3. 次层沿用 BarGrouping；series 序号接在主层之后。
4. 工作簿包含主层+次层。
5. parse 第二个 barChart 到 SecondaryBarSeries。
6. Canonical 允许两个 barChart 组合。
7. 次值轴标题/字体/旋转复用现有字段。

## 后果

- 正向：柱状图可双量纲对比。
- 限制：bar+bar 叠加、多级次轴、bar+bar+line 未支持。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留两个 barChart 与 Right 标题。
