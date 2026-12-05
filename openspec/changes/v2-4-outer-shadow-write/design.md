## Context

`a:outerShdw` 位于 `p:spPr/a:effectLst`，颜色子元素可带 `a:alpha`。

## Decisions

1. 仅支持 `p:sp`/`p:pic` 等有 `p:spPr` 的形状。
2. 保留 `a:effectLst` 内其它效果，只替换/追加 `outerShdw`。
3. 空颜色默认黑色；alpha 未设置为不透明。
4. `effectDag` 与无 spPr 明确拒绝。
5. 首版不做 glow/softEdge/reflection。

## Non-goals

效果动画、主题效果引用、effectDag、内阴影、发光、柔边、倒影。
