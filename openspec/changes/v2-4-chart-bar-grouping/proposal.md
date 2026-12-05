## Why

柱状图目前固定 clustered；堆叠/百分比堆叠是报表常见需求，且只改 grouping 与字段，不需要新 plot 类型。

## What Changes

- `ChartSpec` / `ChartData` 追加 `BarGrouping string`：空/clustered/stacked/percentStacked。
- barChart 与 bar3DChart 使用该 grouping；解析回读。
- 非法值或非柱类型设置返回 `ErrInvalidArgument`。
- 失败零残留。

本变更 **不包含** 面积/折线堆叠、次轴堆叠、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-bar-grouping`: 柱状图分组方式。

## Impact

- 公共 API：`ChartSpec.BarGrouping` / `ChartData.BarGrouping` 字段。
- 内部：`internal/chart/build/parse/canonical`。
- 文档：ADR-055、README、CHANGELOG、兼容矩阵。
- 风险：客户端可能按主题调整堆叠标签/轴。
