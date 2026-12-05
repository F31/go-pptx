## Context

`c:marker` 用于 line/scatter/bubble 系列，字段为 symbol/size/spPr。

## Decisions

1. 空 symbol 默认 circle；size=0 省略。
2. 颜色复用 ChartColor，仅 solidFill/ln。
3. 仅 line/scatter/bubble 接受；其它类型拒绝。
4. canonical 校验 marker 子集。

## Non-goals

3D/渐变/图片标记、复杂线型、逐点标记。
