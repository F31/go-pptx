## Why

轴标题 runs 已支持粗体/斜体/颜色/字号/字体族；下划线、删除线与主题色是剩余常用文本样式。

## What Changes

- `ChartTitleRun` 追加 `Underline` / `Strike` / `SchemeColor`。
- 写 rPr 的 u/strike 属性与 `a:schemeClr`。
- 解析回读；Canonical 允许 schemeClr。
- 白名单校验；Color 与 SchemeColor 互斥。

不包含：超链接、渐变文字、阴影/发光、任意主题色变换。

## Capabilities

### New Capabilities

- `chart-title-run-decoration`: 轴标题 run 下划线/删除线/主题色。

## Impact

- 公共 API：`ChartTitleRun` 追加 3 个字段，无新类型。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`。
- 文档：ADR-075、CHANGELOG、兼容矩阵。
- 风险：客户端可能忽略某些下划线样式。
