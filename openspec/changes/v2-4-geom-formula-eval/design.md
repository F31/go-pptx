## Context

`a:gd@fmla` 是空格分隔的前缀指令，参数最多 3 个。

## Decisions

1. 只处理字面量/scope guide，不实现嵌套表达式。
2. 语义对齐 LibreOffice `customshapegeometry.cxx`。
3. 角度单位 1/60000 度；`at2` 返回同一单位。
4. `pin` 夹取中间参数。
5. 任何非法输入返回 `ErrInvalidArgument`。

## Non-goals

嵌套表达式、guide 依赖图、角度归一化、客户端差异模拟。
