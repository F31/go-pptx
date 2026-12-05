## Why

图例已支持位置/布局/字体，但仍无法加边框；边框是图例可读性的最后一项常用样式。

## What Changes

- 新增 `ChartLegendBorder`（NoLine/Width/Color）。
- `ChartSpec` / `ChartData` 追加 `LegendBorder *ChartLegendBorder`。
- 写 legend `c:spPr/a:ln`（noFill 或 solidFill+srgbClr+width）。
- 解析回读；Canonical 允许 spPr/ln。
- 非法颜色/宽度拒绝。

不包含：圆角/阴影/渐变边框、图例填充。

## Capabilities

### New Capabilities

- `chart-legend-border`：图例边框。

## Impact

- 公共 API：新增 1 个类型 + 字段；type 计数 207→208。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`。
- 文档：ADR-069、CHANGELOG、兼容矩阵、API 计数。
- 风险：客户端可能按主题覆盖边框样式。
