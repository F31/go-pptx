# ADR-061: 逐系列隐藏图例

## 状态

已接受（2026-12-04，v2.4 第二十五批）。

## 决策

1. `ChartSpec/ChartData.LegendHiddenSeries []int`；仅非负索引。
2. build 在 legendPos 后按索引写 `legendEntry/idx/delete=1`，再写 overlay。
3. parse 收集 delete=1 的 legendEntry idx。
4. CanonicalLegend 允许 legendEntry，要求 idx/delete 存在。
5. 不做字体/边框/布局。

## 后果

- 正向：可按系列隐藏图例；纯字段追加。
- 限制：索引需与系列顺序一致；越界由客户端忽略。
- 验证：单元往返/Canonical；PowerPoint/WPS/LibreOffice 重存保留 legendEntry。
