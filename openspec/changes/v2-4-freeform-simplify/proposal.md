## Why

手势输入常含抖动/密集点；直接写 lnTo 会产生大量冗余命令。用 Ramer-Douglas-Peucker 按容差简化点序列，可在不新增路径 API 的前提下实现自适应拟合。

## What Changes

- `FreeformSpec` 追加 `SimplifyTolerance EMU`：>0 时写路径前做 RDP 简化。
- 容差为负返回 `ErrInvalidArgument`；简化后至少保留 2 点。
- 可与 Smooth/Tension 组合；包围盒仍按原始点计算。
- 失败零残留。

本变更 **不包含** 压感数据解析、贝塞尔最小二乘拟合、公式求值、OLE/SmartArt。

## Capabilities

### New Capabilities

- `freeform-simplify`: freeform 点序列自适应简化。

## Impact

- 公共 API：`FreeformSpec.SimplifyTolerance` 字段。
- 文档：ADR-057、兼容矩阵。
- 风险：RDP 为几何近似，容差过大可能丢失细节。
