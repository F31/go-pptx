## Why

柱+线组合已支持；柱+面积是另一种常见组合，可复用同一共享轴模型，扩展组合图覆盖面。

## What Changes

- `ChartSpec` / `ChartData` 追加 `AreaSeries []ChartSeries`：仅主 `ChartBar` 时作为面积叠加层。
- 构建第三个 `areaChart` plot（可与 LineSeries 共存），共享 cat/val 轴。
- 解析/Canonical/SetData 支持 bar+line+area 多 overlay（最多 3 个 plot）。
- 失败零残留。

本变更 **不包含** 次坐标轴面积层、堆叠/百分比、其他组合图、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-combo-area`: 柱+面积组合图。

## Impact

- 公共 API：`ChartSpec.AreaSeries` / `ChartData.AreaSeries` 字段。
- 内部：`internal/chart/build/parse/canonical`。
- 文档：ADR-054、README、CHANGELOG、兼容矩阵。
- 风险：仅共享主轴；客户端可能重排 plot 顺序。
