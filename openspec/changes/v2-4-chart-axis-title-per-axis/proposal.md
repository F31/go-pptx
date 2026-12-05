## Why

轴标题已支持共享字号/字体族；类别/值/次值轴常需不同样式。

## What Changes

- `ChartAxisOptions` 追加 Category/Value/SecondaryValue 的 TitleFontSize 与 TitleFontFamily 覆盖字段。
- 0/空回退到共享 `TitleFontSize` / `TitleFontFamily`。
- 按轴构建/解析；非法字号或字符拒绝。

不包含：任意富文本、按轴颜色/粗体/斜体。

## Capabilities

### New Capabilities

- `chart-axis-title-per-axis`：按轴标题字号/字体族覆盖。

## Impact

- 公共 API：`ChartAxisOptions` 追加 6 个字段，无新类型。
- 内部：`internal/chart/{types,build,parse,frag}.go`。
- 文档：ADR-071、CHANGELOG、兼容矩阵。
- 风险：客户端缺少字体时回退。
