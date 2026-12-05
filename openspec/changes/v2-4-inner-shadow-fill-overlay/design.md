## Context

`a:innerShdw` 与 `a:outerShdw` 字段相近；`a:fillOverlay` 是 fill 容器，不是直接颜色。

## Decisions

1. 复用 setEffect/clearEffect。
2. innerShdw 不写 algn。
3. fillOverlay 颜色用 `a:solidFill` 包裹。
4. 读侧遇到 solidFill 时下钻取颜色。
5. 只支持 solidFill 覆盖。

## Non-goals

a14 blur、gradient/pattern fillOverlay、effectDag。
