# ADR-063: 图例字体族

## 状态

已接受（2026-12-04，v2.4 第二十七批）。

## 决策

1. `LegendFontFamily` 非空时写 legend txPr/defRPr 下的 `a:latin typeface`。
2. 即使 fontSize=0，只要 fontFamily 非空也写 txPr。
3. parse 读 latin@typeface；CanonicalLegendTxPr 允许 latin。
4. 控制字符/XML 非法值拒绝。
5. 不做 ea/cs 字体/边框/布局。

## 后果

- 正向：图例字体族可写可读；纯字段追加。
- 限制：客户端缺少字体时回退。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 Arial。
