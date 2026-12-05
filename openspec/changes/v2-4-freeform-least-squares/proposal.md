## Why

freeform 已有 Catmull-Rom 平滑，但缺少按点集做最小二乘贝塞尔拟合的能力。

## What Changes

- `FreeformSpec` 追加 `LeastSquares bool`。
- 打开曲线按每 3 个区间分段，对每段固定端点做三次贝塞尔最小二乘拟合。
- 点不足/奇异矩阵回退到折线或 Catmull-Rom 段。
- `Close + LeastSquares` 显式拒绝。

不包含：闭环最小二乘、自适应分段、压感权重、G2 连续。

## Capabilities

### New Capabilities

- `freeform-least-squares`: freeform 三次贝塞尔最小二乘拟合。

## Impact

- 公共 API：`FreeformSpec.LeastSquares` 字段。
- 内部：`pptx/freeform.go`。
- 文档：ADR-081、CHANGELOG、兼容矩阵。
- 风险：单段拟合质量取决于采样；闭环不支持。
