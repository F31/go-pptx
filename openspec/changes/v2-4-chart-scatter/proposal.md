## Why

现有图表都是分类轴；散点图需要数值 X/Y 两轴，是分析类报表的常见类型。补齐散点图可覆盖 X/Y 相关关系，而不引入组合图/3D 复杂度。

## What Changes

- `ChartType` 追加 `ChartScatter`；String=`scatter`、PlotElement=`scatterChart`。
- `ChartSeries` 追加 `XValues []float64`；散点图要求与 `Values` 等长，类别可空。
- 构建 `xVal`/`yVal` + 两个 valAx；工作簿 A 列写 X 值。
- 解析/Canonical/SetData 接受散点；Canonical 系列允许 xVal/yVal，轴要求两个 valAx。
- 失败零残留。

本变更 **不包含** 气泡图、组合图、3D 散点、平滑线配置、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-scatter`: 散点图读写。

## Impact

- 公共 API：`ChartScatter` 常量、`ChartSeries.XValues`。
- 内部：`internal/chart` types/build/parse/canonical/workbook。
- 文档：ADR-046、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：散点轴标签/刻度默认值由客户端决定；不使用 CategoryAsDate。
