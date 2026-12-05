## Context

组合图需要 plotArea 内两个 plot 共享 axId；现有 build/parse/canonical 都假设单 plot。

## Decisions

1. 只支持主 `ChartBar` + 叠加 `ChartLine`；`LineSeries` 为空时行为完全不变。
2. 工作簿首列仍类别，主系列从 B 开始，叠加系列从 len(主系列)+2 开始；BuildChartSpaceXML 用偏移写列引用。
3. Canonical：plotArea 最多两个 plot；两个时必须是 bar+line，各自有 2 个 axId，轴仍为 1 cat/date + 1 val。
4. Parse：首个受限 plot 为主；若还有 lineChart 则读入 LineSeries。
5. 不做次坐标轴/面积/散点组合/多线叠加。

## Non-goals

次坐标轴、面积/散点组合、多线叠加、OLE/SmartArt。
