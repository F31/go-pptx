## Why

图例已支持位置/隐藏/字号/overlay；字体族是图例样式下一项可独立补齐的配置。

## What Changes

- `ChartSpec` / `ChartData` 追加 `LegendFontFamily string`。
- 构建 legend txPr 的 `defRPr` 下 `a:latin@typeface`；解析回读。
- CanonicalLegendTxPr 允许 latin。
- 控制字符拒绝。

本变更 **不包含** 图例边框/布局、ea/cs 字体、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-legend-font`: 图例字体族。

## Impact

- 公共 API：`LegendFontFamily` 字段。
- 内部：`internal/chart/build/parse/canonical`。
- 文档：ADR-063、CHANGELOG、兼容矩阵。
- 风险：客户端缺少字体时回退。
