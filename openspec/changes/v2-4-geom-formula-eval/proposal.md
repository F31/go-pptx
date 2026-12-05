## Why

现有几何只保存 `a:gd@fmla` 文本，调用方无法求值常见 guide 公式。

## What Changes

- 新增 `EvalGeomFormula(fmla, scope)`。
- 支持 val/abs/at2/cat2/cos/max/min/mod/pin/sat2/sin/sqrt/tan 与 */、+-、+/、?:、ifelse。
- 安全错误：未知指令/变量、错参数、除零、负数开方返回 `ErrInvalidArgument`。

不包含：嵌套表达式、guide 依赖图求值、角度归一化。

## Capabilities

### New Capabilities

- `geom-formula-eval`: DrawingML guide 前缀公式求值。

## Impact

- 公共 API：新增导出函数（类型/方法计数不变）。
- 文档：ADR-082、CHANGELOG、兼容矩阵。
