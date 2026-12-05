## Why

折线/散点/气泡无法按系列配置标记样式。

## What Changes

- 新增 `ChartMarker`。
- `ChartSeries.Marker` 写/读 `c:ser/c:marker`。
- 支持 symbol/size/纯色填充/线条。
- canonical 接受 marker 子集。

不包含：3D/渐变/图片标记、复杂线型。

## Capabilities

### New Capabilities

- `chart-series-marker`: 图表系列标记。

## Impact

- 公共 API：新增 `ChartMarker`（导出类型 220）。
- 文档：ADR-092、CHANGELOG、兼容矩阵。
