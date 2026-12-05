# ADR-055: 柱状图分组方式

## 状态

已接受（2026-12-04，v2.4 第十九批）。

## 背景

柱状图固定 clustered；堆叠/百分比堆叠是报表常见需求。

## 决策

1. `ChartSpec/ChartData.BarGrouping`：空（默认 clustered）、clustered、stacked、percentStacked。
2. 仅 ChartBar / ChartBar3D 可设置；其他类型非空报错。
3. build 写 `c:grouping`；parse 读回。
4. 不改变 plot/轴/canonical 元素白名单。
5. 不做面积/折线堆叠、次轴堆叠。

## 后果

- 正向：堆叠柱可用；纯字段追加。
- 限制：客户端可能调整堆叠标签/轴。
- 验证：单元 stacked/percentStacked 往返；PowerPoint/WPS/LibreOffice 重存保留 grouping。
