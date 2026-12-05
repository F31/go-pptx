## ADDED Requirements

### Requirement: Line secondary series
`ChartSpec/ChartData.SecondaryLineSeries` SHALL 在 ChartLine 上写第二个 lineChart 与次坐标轴。解析 SHALL 回读次层系列。非 line 图使用 SHALL 返回 ErrInvalidArgument。

#### Scenario: Line+line round-trip
- **WHEN** ChartLine with two primary and one secondary series
- **THEN** chart XML has two lineChart groups and 2 catAx/2 valAx
- **AND** Data().SecondaryLineSeries has one series
