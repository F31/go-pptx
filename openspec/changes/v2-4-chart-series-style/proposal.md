## Why

图表系列只能使用主题默认颜色，无法按系列显式着色。

## What Changes

- 新增 `ChartColor`、`ChartSeriesStyle`。
- `ChartSeries.Style` 写 `c:spPr` 的 solidFill/ln。
- 读侧与 canonical 支持该子集。

不包含：渐变/图案/图片填充、dash/cap/join。

## Capabilities

### New Capabilities

- `chart-series-style`: 图表系列纯色填充/线条。

## Impact

- 公共 API：新增 2 个导出类型（导出类型 219）。
- 文档：ADR-091、CHANGELOG、兼容矩阵。
