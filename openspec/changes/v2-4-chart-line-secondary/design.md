## Context

组合图已写多个 chart group；line 图可复用同一模式。

## Decisions

1. `SecondaryLineSeries` 仅允许 ChartLine。
2. 主层用 catAx/valAx，次层用 catAx+2/valAx+2。
3. 次层 series 序号接在主层之后。
4. 工作簿系列包含主层+次层。
5. parse 第二个 lineChart 到 SecondaryLineSeries，并置 SecondaryAxis=true。
6. Canonical 允许两个 lineChart 组合。
7. 次值轴标题/字体/旋转复用现有字段。

## Non-goals

bar+bar、scatter+line、多级次轴、任意组合。
