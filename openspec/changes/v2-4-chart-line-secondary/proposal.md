## Why

图表现只有 bar+line/area 可走次坐标轴；折线图无法同时展示两个量纲。

## What Changes

- `ChartSpec` / `ChartData` 追加 `SecondaryLineSeries []ChartSeries`。
- ChartLine 主层写 `Series`，次层写第二个 `lineChart` + 次坐标轴。
- parse 回读次层系列并置 `SecondaryAxis=true`。
- 工作簿包含次层系列数据。
- 次值轴标题/样式复用现有字段。

不包含：bar+bar、scatter+line、多个次轴、任意组合。

## Capabilities

### New Capabilities

- `chart-line-secondary`: 折线图次坐标轴系列。

## Impact

- 公共 API：`ChartSpec/ChartData` 追加字段，无新类型。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`、`pptx/chart.go`、`pptx/batch.go`。
- 文档：ADR-076、CHANGELOG、兼容矩阵。
- 风险：客户端可能只读首个 lineChart。
