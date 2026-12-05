# ADR-070: 图例背景填充

## 状态

已接受（2026-12-05，v2.4 第三十四批）。

## 决策

1. 新增 `ChartLegendFill`：NoFill、Color（RRGGBB）。
2. `ChartSpec` / `ChartData` 以指针追加 `LegendFill`；nil=默认。
3. 与 `LegendBorder` 合并到单个 `c:spPr`：先填充，后 `a:ln`。
4. NoFill 写 `<a:noFill/>`；否则 solidFill/srgbClr。
5. 非 NoFill 时 Color 必须 6 位十六进制。
6. Canonical 允许 spPr 下 noFill/solidFill/ln 的合法组合。
7. 不做渐变/图片/图案/透明度/主题色。

## 后果

- 正向：图例可设背景色并与边框共存；type 计数 208→209。
- 限制：客户端可能按主题覆盖填充。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 FFFF00 与红框。
