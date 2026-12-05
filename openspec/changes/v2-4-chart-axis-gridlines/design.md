## Context

`majorGridlines` / `minorGridlines` 属于 catAx/valAx，样式在 c:spPr/a:ln。

## Decisions

1. 空网格线对象写空节点，使用默认样式。
2. NoLine 写 a:noFill。
3. 次值轴不重复继承 value gridlines。
4. canonical 只接受 spPr/ln 子集。

## Non-goals

次轴独立网格线、3D 网格线、渐变/图片线。
