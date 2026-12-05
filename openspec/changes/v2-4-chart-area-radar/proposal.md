## Why

圆环图补齐后，面积图与雷达图仍缺失；两者数据模型与折线图相同，主要差异是 plot 元素与样式标记，适合作为图表类型扩展的下一批。

## What Changes

- `ChartType` 追加 `ChartArea` / `ChartRadar`；String/PlotElement/FromPlot 同步。
- 构建 `areaChart`（standard 分组）与 `radarChart`（marker 样式），两者写 cat/val 轴。
- 解析/Canonical/SetData 接受两类；沿用现有轴扩展与系列校验。
- 失败零残留。

本变更 **不包含** 组合图、面积图堆叠/百分比、雷达填充样式配置、3D/散点/气泡图、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-area-radar`: 面积图与雷达图读写。

## Impact

- 公共 API：`ChartArea` / `ChartRadar` 常量。
- 内部：`internal/chart` types/build/parse/canonical/frag。
- 文档：ADR-044、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：area 分组固定 standard，radar 固定 marker；客户端可能按主题调整样式。
