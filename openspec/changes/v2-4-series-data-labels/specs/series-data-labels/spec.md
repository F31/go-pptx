## ADDED Requirements

### Requirement: Series data labels
`ChartSeries.DataLabel` SHALL 写 `c:ser/c:dLbls`，并在 `Data()` 读回；支持主系列与折线 overlay，位置仅空/`ctr`。

#### Scenario: Bar series label
- **WHEN** a bar primary series has DataLabel Show=true Position=ctr
- **THEN** XML contains ser-level dLbls
- **AND** Data() returns the label

#### Scenario: Line labels
- **WHEN** a line primary or line overlay series has DataLabel ctr
- **THEN** XML contains ser-level dLbls

#### Scenario: Reject area overlay label
- **WHEN** an area overlay series has DataLabel
- **THEN** validation returns ErrInvalidArgument
