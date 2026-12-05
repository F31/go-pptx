## ADDED Requirements

### Requirement: Chart axis number format
`ChartAxisOptions` SHALL 支持值轴/类别轴/次值轴的 `c:numFmt` 格式码。

#### Scenario: Value percent format
- **WHEN** ValueNumberFormat is "0.0%"
- **THEN** valAx contains numFmt formatCode="0.0%"
- **AND** Data() returns the format
