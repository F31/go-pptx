## ADDED Requirements

### Requirement: Area line combo
`ChartArea` SHALL 支持 `LineSeries` 叠加，并可通过 `SecondaryAxis` 使用次坐标轴。

#### Scenario: Area plus line
- **WHEN** ChartArea has both Series and LineSeries
- **THEN** chart XML contains both areaChart and lineChart
- **AND** Data() round-trips LineSeries

#### Scenario: Area plus line secondary
- **WHEN** SecondaryAxis is true
- **THEN** chart XML contains two catAx and two valAx
