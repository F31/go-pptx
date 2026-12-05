## Why

`AddFreeform` 只写直线段；手势输入通常需要平滑曲线。用 Catmull-Rom 转 cubicBezTo 可在不引入新路径 API 的情况下补齐平滑 freeform。

## What Changes

- `FreeformSpec` 追加 `Smooth bool`。
- `Smooth=true` 时把页面点序列转成 cubicBezTo 控制点；支持 open/closed（闭环 wrap）。
- 仍然自动包围盒/平移，复用 `AddCustomShape`。
- 新增平滑 freeform 测试与客户端金样。

本变更 **不包含** 手绘压感/自适应拟合、公式求值、组合图、OLE/SmartArt。

## Capabilities

### New Capabilities

- `freeform-smooth`: 平滑折线拟合。

## Impact

- 公共 API：`FreeformSpec.Smooth`（字段追加）。
- 文档：ADR-050、README、CHANGELOG、兼容矩阵。
- 风险：Catmull-Rom 是近似拟合，不保证通过所有原始点之外的控制点；控制点取整可能产生 1 EMU 误差。
