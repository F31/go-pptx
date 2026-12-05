## ADDED Requirements

### Requirement: Bar secondary series
`ChartSpec/ChartData.SecondaryBarSeries` SHALL 在 ChartBar 上写第二个 barChart 与次坐标轴。解析 SHALL 回读次层系列。非 bar 图或与 Line/Area 叠加同时使用 SHALL 返回 ErrInvalidArgument。

#### Scenario: Bar+bar round-trip
- **WHEN** ChartBar with primary and secondary series
- **THEN** chart XML has two barChart groups and 2 catAx/2 valAx
- **AND** Data().SecondaryBarSeries has the secondary series
