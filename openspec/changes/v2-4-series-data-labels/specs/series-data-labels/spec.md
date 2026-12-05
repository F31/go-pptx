## ADDED Requirements

### Requirement: Series data labels
`ChartSeries.DataLabel` SHALL 写 `c:ser/c:dLbls`，并在 `Data()` 读回；支持主系列与常见 overlay，位置按图表类型限制。

#### Scenario: Bar series label
- **WHEN** a bar primary series has DataLabel Show=true Position=ctr
- **THEN** XML contains ser-level dLbls
- **AND** Data() returns the label

#### Scenario: Line labels
- **WHEN** a line primary or line overlay series has DataLabel ctr
- **THEN** XML contains ser-level dLbls

#### Scenario: Area overlay default label
- **WHEN** an area overlay series has DataLabel with empty position
- **THEN** XML contains ser-level dLbls

#### Scenario: Reject area ctr label
- **WHEN** an area series has DataLabel Position=ctr
- **THEN** validation returns ErrInvalidArgument
