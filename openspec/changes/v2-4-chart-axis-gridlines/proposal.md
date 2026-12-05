## Why

图表网格线只能依赖客户端默认，无法按轴配置颜色/线宽或隐藏。

## What Changes

- 新增 `ChartGridlines`。
- `ChartAxisOptions` 增加值轴/类别轴主次网格线。
- 写/读 `c:majorGridlines` / `c:minorGridlines`。
- canonical 支持 gridlines 子集。

不包含：次轴独立网格线、3D 网格线、渐变线。

## Capabilities

### New Capabilities

- `chart-axis-gridlines`: 图表轴网格线。

## Impact

- 公共 API：新增 `ChartGridlines`（导出类型 221）。
- 文档：ADR-093、CHANGELOG、兼容矩阵。
