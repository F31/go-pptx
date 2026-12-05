# ADR-069: 图例边框

## 状态

已接受（2026-12-05，v2.4 第三十三批）。

## 决策

1. 新增 `ChartLegendBorder`：NoLine、Width（EMU）、Color（RRGGBB）。
2. `ChartSpec` / `ChartData` 以指针追加 `LegendBorder`；nil=默认。
3. NoLine 写 `<a:noFill/>`；否则写 `solidFill/srgbClr`，Width=0 默认 12700。
4. 非 NoLine 时 Color 必须 6 位十六进制；宽度 >=0。
5. 解析 noFill/srgbClr/ln@w 回读。
6. Canonical 允许并校验 legend spPr/ln。
7. PowerPoint 16 在 legend 同时有 manualLayout 时会丢弃 spPr/txPr；L3 将边框/字体与布局分到不同样本。

## 后果

- 正向：图例可加实线边框或去边框；type 计数 207→208。
- 限制：不支持圆角/阴影/渐变、主题色；与 manualLayout 共用时 PowerPoint 可能丢样式。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 25400/FF0000。
