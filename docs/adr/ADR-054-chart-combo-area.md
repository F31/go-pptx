# ADR-054: 柱+面积组合图

## 状态

已接受（2026-12-04，v2.4 第十八批）。

## 背景

柱+线已支持；柱+面积是另一种共享轴组合，可复用 series offset 与多 plot 判定。

## 决策

1. `ChartSpec/ChartData.AreaSeries`；仅主 `ChartBar` 有效，可与 LineSeries 共存。
2. 工作簿列顺序：主系列、line overlay、area overlay；build 用 offset。
3. plotArea 顺序 barChart、lineChart（若有）、areaChart（若有），共享 axId。
4. Canonical 允许 1 个 bar + 1~2 个 line/area overlay，最多 3 plot。
5. 不做面积次轴/堆叠/百分比/其他组合。

## 后果

- 正向：bar+area、bar+line+area 可用；纯字段追加。
- 限制：仅共享主轴；客户端可能重排 plot/图例。
- 验证：单元往返/Canonical/非法组合；PowerPoint/WPS/LibreOffice 重存保留 3 plot。
