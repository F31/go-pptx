## Why

轴标题已支持富文本 runs，但主图表标题仍只能纯文本。

## What Changes

- `ChartSpec` / `ChartData` 追加 `TitleRuns []ChartTitleRun`。
- 非空时优先于 `Title`，复用轴标题 run 构建器。
- parse 回读主标题 runs；纯文本 Title 仍为拼接结果。
- 复用 run 校验与 Canonical title 子树。

不包含：标题超链接、渐变文字、独立段落属性。

## Capabilities

### New Capabilities

- `chart-title-runs`: 主图表标题富文本。

## Impact

- 公共 API：`ChartSpec/ChartData` 追加字段，无新类型。
- 内部：`internal/chart/{types,build,parse,frag}.go`、`pptx/chart.go`、`pptx/batch.go`。
- 文档：ADR-080、CHANGELOG、兼容矩阵。
- 风险：客户端可能重写为单 run。
