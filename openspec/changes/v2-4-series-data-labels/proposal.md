## Why

图表只有图表级数据标签，无法按系列控制。

## What Changes

- `ChartSeries.DataLabel`。
- 写/读 `c:ser/c:dLbls`。
- 仅主系列、部分图表类型；位置仅 `ctr`。
- overlay/line 系列显式拒绝。

不包含：折线系列标签、按点 dLbl、任意 dLblPos。

## Capabilities

### New Capabilities

- `series-data-labels`: 系列级数据标签。

## Impact

- 公共 API：`ChartSeries.DataLabel` 字段。
- 文档：ADR-090、CHANGELOG、兼容矩阵。
