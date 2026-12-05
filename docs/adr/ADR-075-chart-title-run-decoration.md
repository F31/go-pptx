# ADR-075: 轴标题 run 下划线/删除线/主题色

## 状态

已接受（2026-12-05，v2.4 第三十九批）。

## 决策

1. `ChartTitleRun.Underline` 白名单：空/none/sng/dbl/heavy。
2. `Strike` 白名单：空/noStrike/sngStrike/dblStrike。
3. `SchemeColor` 白名单：bg1/tx1/bg2/tx2/accent1..6/hlink/folHlink/phClr。
4. Color 与 SchemeColor 互斥；SchemeColor 写 `a:schemeClr`。
5. 解析 u/strike/schemeClr 回读；Canonical 允许 schemeClr。
6. 不做超链接、渐变文字、阴影/发光。

## 后果

- 正向：轴标题 run 可下划线/删除线/主题色；无新类型。
- 限制：客户端可能忽略部分下划线样式；不支持主题色变换。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 u/schemeClr。
