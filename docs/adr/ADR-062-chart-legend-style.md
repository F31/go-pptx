# ADR-062: 图例字号与 overlay

## 状态

已接受（2026-12-04，v2.4 第二十六批）。

## 决策

1. `LegendFontSize` 1..400 pt；0 不写 txPr。
2. build 写 `txPr/bodyPr/lstStyle/p/pPr/defRPr@sz` 与 endParaRPr；overlay val=1/0。
3. parse 读 defRPr@sz/overlay。
4. CanonicalLegend 增加 txPr 白名单校验。
5. 不做边框/布局/字体族。

## 后果

- 正向：图例字号/overlay 可写可读；纯字段追加。
- 限制：客户端可能按主题覆盖字号。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 sz/overlay。
