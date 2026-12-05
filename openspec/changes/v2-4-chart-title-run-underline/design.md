## Context

rPr 支持 u/strike 属性；solidFill 可含 schemeClr。

## Decisions

1. `Underline` 白名单：空/none/sng/dbl/heavy。
2. `Strike` 白名单：空/noStrike/sngStrike/dblStrike。
3. `SchemeColor` 白名单：bg1/tx1/bg2/tx2/accent1..6/hlink/folHlink/phClr。
4. Color 与 SchemeColor 互斥；Color 仍写 srgbClr。
5. 解析 u/strike/schemeClr 回读。
6. Canonical 允许 solidFill 下 schemeClr。

## Non-goals

超链接、渐变文字、阴影/发光、主题色变换列表。
