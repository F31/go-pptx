## Why

图表现有 bar+line/area 与 line+line；双轴柱对比（bar+bar）仍缺失。

## What Changes

- `ChartSpec` / `ChartData` 追加 `SecondaryBarSeries []ChartSeries`。
- ChartBar 主层写 `Series`，次层写第二个 `barChart` + 次坐标轴。
- parse 回读次层系列；工作簿包含次层数据。
- 次值轴标题/样式复用现有字段。
- 与 LineSeries/AreaSeries 互斥。

不包含：bar+bar 叠加、多个次轴、bar+scatter。

## Capabilities

### New Capabilities

- `chart-bar-secondary`: 柱状图次坐标轴系列。

## Impact

- 公共 API：追加字段，无新类型。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`、`pptx/chart.go`、`pptx/batch.go`。
- 文档：ADR-077、CHANGELOG、兼容矩阵。
- 风险：客户端可能只读首个 barChart。
