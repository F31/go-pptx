## Why

轴标题已支持纯文本；字号/字体族是下一项低风险、可独立补齐的样式能力。

## What Changes

- `ChartAxisOptions` 追加 `TitleFontSize` / `TitleFontFamily`。
- 轴标题 `a:rPr` 写字号与 `a:latin@typeface`；解析回读。
- CanonicalRichText 允许 `a:latin`。
- 控制字符/非法字号拒绝。

不包含：类别/值轴独立格式、旋转、富文本。

## Capabilities

### New Capabilities

- `chart-axis-title-font`：轴标题字号/字体族。

## Impact

- 公共 API：`ChartAxisOptions` 追加字段。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`。
- 文档：ADR-065、CHANGELOG、兼容矩阵。
- 风险：客户端缺少字体时回退。
