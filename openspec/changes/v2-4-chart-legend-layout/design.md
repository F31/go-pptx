## Context

legend 支持 `c:layout`；本库只需 factor 模式的 manualLayout。

## Decisions

1. `ChartLegendLayout` 四字段均归一化到 0..1。
2. 指针非 nil 时必须 `Width>0`、`Height>0`；X/Y/宽/高均 ≤1。
3. 写 `layoutTarget=inner`、四 Mode=factor、x/y/w/h。
4. 解析只接受 factor 模式；缺字段则整体忽略。
5. Canonical 允许 layout/manualLayout 白名单。
6. 与 legendPos 共存；客户端可能自行调整。

## Non-goals

图例边框、自动避让、像素布局、布局目标 outer。
