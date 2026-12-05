## Why

已有 bar+line、bar+area、line+line，但 area 主图不能叠加折线。

## What Changes

- `ChartArea` 支持 `LineSeries`。
- `SecondaryAxis` 支持 area+line。
- 读侧解析 area 后的 lineChart。
- canonical 允许 areaChart+lineChart。

不包含：scatter+line、area+bar、更多多轴组合。

## Capabilities

### New Capabilities

- `area-line-combo`: 面积图叠加折线。

## Impact

- 公共 API：无新增类型/方法，复用现有字段。
- 文档：ADR-089、CHANGELOG、兼容矩阵。
