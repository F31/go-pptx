## Context

legend 支持 `c:spPr/a:ln`；只需 noFill 或单色实线。

## Decisions

1. `ChartLegendBorder`：NoLine、Width（EMU）、Color（RRGGBB）。
2. NoLine=true 写 `<a:noFill/>`；否则写 `<a:solidFill><a:srgbClr val="..."/></a:solidFill>`。
3. Width=0 默认 1pt（12700 EMU）。
4. 非 NoLine 时 Color 必须是 6 位十六进制。
5. 解析 noFill/srgbClr/ln@w 回读。
6. Canonical 允许并校验 spPr/ln/solidFill/srgbClr/noFill。

## Non-goals

圆角/阴影/渐变边框、图例填充、主题色。
