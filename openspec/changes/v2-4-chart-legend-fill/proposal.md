## Why

图例已支持边框，但背景仍只能由客户端默认填充；图例填充是剩余最后一项常用样式。

## What Changes

- 新增 `ChartLegendFill`（NoFill/Color）。
- `ChartSpec` / `ChartData` 追加 `LegendFill *ChartLegendFill`。
- legend `spPr` 同时承载填充与边框；实线/无边框逻辑复用。
- 解析回读；Canonical 允许 spPr 下填充与 ln。
- 非法颜色拒绝。

不包含：渐变/图片/图案填充、透明度、边框圆角。

## Capabilities

### New Capabilities

- `chart-legend-fill`：图例背景填充。

## Impact

- 公共 API：新增 1 个类型 + 字段；type 计数 208→209。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`。
- 文档：ADR-070、CHANGELOG、兼容矩阵、API 计数。
- 风险：客户端可能按主题覆盖图例填充。
