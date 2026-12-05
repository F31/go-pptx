## ADDED Requirements

### Requirement: Chart title runs
`ChartSpec/ChartData.TitleRuns` SHALL 在主标题中写多个 run；非空时优先于 Title。解析 SHALL 回读 runs。

#### Scenario: Rich chart title
- **WHEN** TitleRuns contains "Rich" bold and " Title" underline
- **THEN** chart title has two a:r
- **AND** Data().Title == "Rich Title"
- **AND** Data().TitleRuns has matching styles
