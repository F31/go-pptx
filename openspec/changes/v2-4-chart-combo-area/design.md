## Context

柱+线组合已实现；面积 plot 与折线同轴，可复用 series offset 与 canonical 组合判定。

## Decisions

1. `AreaSeries` 仅主 `ChartBar` 时有效；可与 LineSeries 共存。
2. 工作簿列顺序：主系列、line overlay、area overlay；BuildChartSpaceXML 依次写 offset。
3. plotArea 顺序 barChart、lineChart（若有）、areaChart（若有）；共享 axId。
4. Canonical 允许 1 个 bar + 1~2 个 line/area overlay，最多 3 plot。
5. 不做面积次轴/堆叠/百分比/其他组合。

## Non-goals

面积次轴、堆叠/百分比、其他组合图、OLE/SmartArt。
