# ADR-052: 柱+线组合图

## 状态

已接受（2026-12-04，v2.4 第十六批）。

## 背景

组合图是最后一块受限图表能力；柱+线共享 cat/val 轴，不需要次坐标轴。

## 决策

1. `ChartSpec.LineSeries` / `ChartData.LineSeries`：仅主 `ChartBar` 时可作为折线叠加层。
2. 工作簿列：类别 A，主系列 B..，叠加系列紧随主系列之后；BuildChartSpaceXML 用 series offset 写列引用。
3. plotArea 写 barChart + lineChart，共享两个 axId；轴只写一次。
4. Parse：首个受限 plot 为主，第二个 lineChart 读入 LineSeries。
5. Canonical：最多两个 plot；两个时必须是 bar+line、各 2 个 axId，轴仍 1 cat/date + 1 val。
6. 不做次坐标轴/面积/散点组合/多线叠加。

## 后果

- 正向：柱+线组合可用，读写/SetData 兼容；纯字段追加。
- 限制：只支持 bar+line；图例顺序可能由客户端调整。
- 验证：单元往返/Canonical/非法组合；PowerPoint/WPS/LibreOffice 重存保留双 plot。
