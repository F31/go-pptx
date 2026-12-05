## Context

freeform 点序列已有 RDP 与 Catmull-Rom；最小二乘可按固定端点拟合控制点。

## Decisions

1. `LeastSquares` 优先于 `Smooth`。
2. 打开曲线每 3 个区间分一段，共享端点。
3. 每段固定首尾，按弦长参数化解 2×2 正规方程求两个控制点。
4. 点数不足、总弦长为 0、行列式接近 0 时回退为直线段。
5. `Close + LeastSquares` 返回 ErrInvalidArgument。
6. 不做自适应分段/压感权重/G2 连续。

## Non-goals

闭环最小二乘、自适应分段、压感权重、G2 连续、布尔运算。
