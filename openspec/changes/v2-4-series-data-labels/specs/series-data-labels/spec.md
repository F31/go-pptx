## ADDED Requirements

### Requirement: Series data labels
`ChartSeries.DataLabel` SHALL 写 `c:ser/c:dLbls`，并在 `Data()` 读回。

#### Scenario: Bar series label
- **WHEN** a bar primary series has DataLabel Show=true Position=ctr
- **THEN** XML contains ser-level dLbls
- **AND** Data() returns the label

#### Scenario: Reject line label
- **WHEN** a line/overlay series has DataLabel
- **THEN** validation returns ErrInvalidArgument
