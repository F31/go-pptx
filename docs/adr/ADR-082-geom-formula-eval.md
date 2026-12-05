# ADR-082: DrawingML Guide 公式求值

## 状态

已接受（2026-12-05，v2.4.2 开发中）。

## 决策

1. 新增 `EvalGeomFormula(fmla, scope)`，求值 `a:gd@fmla` 前缀公式。
2. 支持 `val/abs/at2/cat2/cos/max/min/mod/pin/sat2/sin/sqrt/tan` 与 `*/`、`+-`、`+/`、`?:`、`ifelse`。
3. 参数只支持字面量与 scope guide；不支持嵌套表达式。
4. 角度单位为 1/60000 度；`at2` 返回同一单位。
5. `pin min value max` 夹取中间值；未知指令/变量、错参数、除零、负数开方返回 `ErrInvalidArgument`。
6. 公式语义对齐 LibreOffice `customshapegeometry.cxx`。

## 后果

- 正向：可在写侧/调用侧解析常见 preset/custom guide 公式。
- 限制：不做嵌套表达式、隐式 guide 依赖求值、角度归一化。
- 风险：客户端对 `pin`/`?:` 边界可能有细微差异；用显式子集降低风险。
