## Why

平滑 freeform 使用固定 Catmull-Rom 比例；手势/自动拟合需要可调张力。追加 `Tension` 可在不新增路径 API 的前提下控制平滑强度。

## What Changes

- `FreeformSpec` 追加 `Tension float64`：0=标准 Catmull-Rom，1=接近直线，范围 [0,1]。
- 控制点缩放系数改为 `(1-Tension)/6`；非法值拒绝且零残留。
- 其余包围盒/平移/事务/预算不变。

本变更 **不包含** 压感/自适应拟合、公式求值、组合图、OLE/SmartArt。

## Capabilities

### New Capabilities

- `freeform-tension`: freeform 平滑张力。

## Impact

- 公共 API：`FreeformSpec.Tension` 字段。
- 文档：ADR-051、兼容矩阵。
- 风险：Tension 只是近似控制，不保证曲线通过额外控制点。
