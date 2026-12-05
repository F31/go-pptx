## Why

图例位置/逐系列隐藏已支持；字体大小与 overlay 是图例可读性的下一层配置。

## What Changes

- `ChartSpec` / `ChartData` 追加 `LegendFontSize int`（pt，0=默认）与 `LegendOverlay bool`。
- 构建 `c:txPr` 的 `a:defRPr@sz` 与 `c:overlay`；解析回读。
- Canonical 允许并校验 legend 的 txPr/overlay。
- 非法字号返回 ErrInvalidArgument。

本变更 **不包含** 图例边框/布局/字体族、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-legend-style`: 图例字号与 overlay。

## Impact

- 公共 API：`LegendFontSize` / `LegendOverlay` 字段。
- 内部：`internal/chart/build/parse/canonical`。
- 文档：ADR-062、CHANGELOG、兼容矩阵。
- 风险：客户端可能按主题覆盖字号。
