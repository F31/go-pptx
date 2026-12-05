# ADR-060: 图表图例位置

## 状态

已接受（2026-12-04，v2.4 第二十四批）。

## 决策

1. `ChartSpec/ChartData.LegendPosition`：空/b/tr/l/r/t。
2. build 在 plotArea 后写 `c:legend/legendPos` + `overlay=0`。
3. parse 回读 legendPos；Canonical 允许最多一个 legend，子元素仅 legendPos/overlay。
4. 非法位置报错。
5. 不做图例字体/边框/逐系列开关。

## 后果

- 正向：图例位置可写可读；纯字段追加。
- 限制：客户端可能按主题调整样式。
- 验证：单元往返/Canonical；PowerPoint/WPS/LibreOffice 重存保留 legendPos。
