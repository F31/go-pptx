# ADR-076: 折线图次坐标轴系列

## 状态

已接受（2026-12-05，v2.4 第四十批）。

## 决策

1. `SecondaryLineSeries` 仅允许 ChartLine。
2. 主层 `Series` 用 catAx/valAx；次层写第二个 lineChart 用 catAx+2/valAx+2。
3. 次层 series 序号接在主层之后；工作簿包含次层数据。
4. parse 第二个 lineChart 到 `SecondaryLineSeries`，并置 `SecondaryAxis=true`。
5. Canonical 允许两个 lineChart 组合与 2 catAx/2 valAx。
6. 次值轴标题/字体/旋转复用现有字段。

## 后果

- 正向：折线图可双量纲对比。
- 限制：仅 line+line；bar+bar、scatter+line、多级次轴未支持。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留两个 lineChart。
