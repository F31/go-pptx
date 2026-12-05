## Context

legend `spPr` 可同时包含填充与 `a:ln`；当前只有边框写入。

## Decisions

1. `ChartLegendFill`：NoFill、Color（RRGGBB）。
2. 与 `LegendBorder` 合并到单个 `c:spPr`：先填充，后 `a:ln`。
3. NoFill 写 `<a:noFill/>`；否则 solidFill/srgbClr。
4. 非 NoFill 时 Color 必须 6 位十六进制。
5. 解析 spPr 直接子填充与 ln；两者可独立存在。
6. Canonical 允许 spPr 下 noFill/solidFill/ln 的合法组合。

## Non-goals

渐变/图片/图案填充、透明度、圆角/阴影、主题色。
