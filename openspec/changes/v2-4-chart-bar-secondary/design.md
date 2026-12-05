## Context

line+line 已证明多 chart group + 次轴模式；bar 可复用。

## Decisions

1. `SecondaryBarSeries` 仅允许 ChartBar，且不能与 LineSeries/AreaSeries 同时使用。
2. 主层 catAx/valAx；次层 catAx+2/valAx+2。
3. 次层沿用 `BarGrouping`，series 序号接在主层之后。
4. 工作簿包含主层+次层。
5. parse 第二个 barChart 到 SecondaryBarSeries。
6. Canonical 允许两个 barChart 组合。
7. 次值轴标题/字体/旋转复用现有字段。

## Non-goals

bar+bar 叠加、多个次轴、bar+scatter、bar+bar+line。
