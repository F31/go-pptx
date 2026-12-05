## Context

Catmull-Rom 固定 1/6 缩放；不同场景需要更紧/更松的曲线。

## Decisions

1. `Tension` 范围 [0,1]；0=标准 1/6，1=控制点退化为端点（近直线）。
2. 缩放系数 `(1-Tension)/6`。
3. NaN/Inf/越界返回 `ErrInvalidArgument`，零残留。
4. 仅影响 `Smooth=true`；非平滑忽略。

## Non-goals

压感/自适应拟合、公式求值、组合图、OLE/SmartArt。
