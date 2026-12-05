## Why

现有图表只支持柱/折/饼。圆环图是最常见的第四类，语义接近饼图但不使用轴；补齐后可直接服务占比类报表，且复用现有 chart Part/工作簿管线。

## What Changes

- `ChartType` 追加 `ChartDoughnut`；`String()="doughnut"`、`PlotElement()="doughnutChart"`。
- 构建 `<c:doughnutChart>` + `holeSize=50` + `firstSliceAng=0`，不写轴。
- 解析/Canonical/SetData 接受 doughnut；仍拒绝误差线/趋势线（与饼图一致）。
- 失败零残留，沿用现有 AddChart 单事务。

本变更 **不包含** 面积图/雷达图/组合图、每图表 holeSize 配置、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-doughnut`: 圆环图读写。

## Impact

- 公共 API：`ChartDoughnut` 常量、`pptx/chart.go`。
- 内部：`internal/chart` 的 types/build/parse/canonical/frag。
- 文档：ADR-043、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：圆环图 holeSize 固定 50；客户端可能按主题调整样式。
