## Why

最后一块受限图表能力是柱+线组合图。它复用同一类别轴和值轴，不需要次坐标轴，适合作为组合图的第一批。

## What Changes

- `ChartSpec` / `ChartData` 追加 `LineSeries []ChartSeries`：仅当主类型为 `ChartBar` 时作为折线叠加层。
- 构建 barChart + lineChart 两个 plot，共享 cat/val 轴；工作簿把 line series 追加到主系列之后。
- 解析/Canonical/SetData 识别 bar+line 双 plot（恰好两个，共享轴）。
- 失败零残留。

本变更 **不包含** 次坐标轴、面积/散点组合、多线叠加、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-combo`: 柱+线组合图。

## Impact

- 公共 API：`ChartSpec.LineSeries` / `ChartData.LineSeries` 字段。
- 内部：`internal/chart` types/build/parse/canonical。
- 文档：ADR-052、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：只支持主 bar + 叠加 line；客户端可能重排图例。
