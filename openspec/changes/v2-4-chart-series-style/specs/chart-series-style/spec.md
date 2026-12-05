## ADDED Requirements

### Requirement: Chart series style
`ChartSeries.Style` SHALL 写 `c:ser/c:spPr` 的纯色填充与线条，并在 `Data()` 读回。

#### Scenario: Solid fill and line
- **WHEN** Style has Fill=FF0000, Line=accent1, LineWidth=12700
- **THEN** spPr contains solidFill and ln
- **AND** Data() returns the same style
