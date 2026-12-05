## Why

图表已支持多种类型/组合，但图例位置仍不可写；图例是报表可读性的基础配置。

## What Changes

- `ChartSpec` / `ChartData` 追加 `LegendPosition string`：空/b/tr/l/r/t。
- 构建 `c:legend/c:legendPos` + `c:overlay=0`；解析回读。
- Canonical 允许 legend 并校验 legendPos 白名单。
- 非法位置返回 `ErrInvalidArgument`。

本变更 **不包含** 图例字体/边框/逐系列开关、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-legend`: 图例位置。

## Impact

- 公共 API：`ChartSpec.LegendPosition` / `ChartData.LegendPosition` 字段。
- 内部：`internal/chart/build/parse/canonical`。
- 文档：ADR-060、README、CHANGELOG、兼容矩阵。
- 风险：客户端可能按主题调整图例样式。
