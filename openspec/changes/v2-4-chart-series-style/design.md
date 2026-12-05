## Context

系列 `c:spPr` 可写纯色填充与线条；图表默认取主题色。

## Decisions

1. 仅支持 solidFill 与 ln/solidFill。
2. RGB 与 Scheme 二选一，非法值拒绝。
3. LineWidth 为 EMU，>=0。
4. canonical 白名单只接受 solidFill/ln 子集。

## Non-goals

渐变、图案、图片填充、线型/端点/连接属性。
