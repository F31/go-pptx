## ADDED Requirements

### Requirement: Chart series marker
`ChartSeries.Marker` SHALL 写/读 `c:ser/c:marker` 的 symbol/size/spPr 子集。

#### Scenario: Diamond marker
- **WHEN** a line series has Marker symbol=diamond size=9
- **THEN** XML contains c:marker with diamond/9
- **AND** Data() returns the marker
