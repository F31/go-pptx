## Why

轴标题已支持纯文本与整体样式，但无法在同一标题内混合粗体、颜色或字号。

## What Changes

- 新增 `ChartTitleRun`（Text/Bold/Italic/Size/FontFamily/Color）。
- `ChartAxisOptions` 追加 Category/Value/SecondaryValue 的 Runs。
- build 写多个 `a:r`；parse 回读 runs。
- CanonicalRichText 允许 `a:solidFill/a:srgbClr`。
- 校验 run 文本/字号/颜色/字体族。

不包含：下划线、删除线、超链接、主题色、复杂段落属性。

## Capabilities

### New Capabilities

- `chart-axis-title-runs`：轴标题富文本 runs。

## Impact

- 公共 API：新增 1 个类型 + 3 个字段；type 计数 209→210。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`。
- 文档：ADR-074、CHANGELOG、兼容矩阵、API 计数。
- 风险：客户端可能重写为单 run。
