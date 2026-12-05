## ADDED Requirements

### Requirement: Axis title runs
`ChartAxisOptions` SHALL 支持 Category/Value/SecondaryValue 的 `ChartTitleRun` 列表；Runs 非空时 SHALL 写多个 `a:r`。解析 SHALL 回读 runs。非法颜色/字号/字符 SHALL 返回 ErrInvalidArgument。

#### Scenario: Rich title runs
- **WHEN** CategoryTitleRuns contains "Q" bold blue and "1" normal
- **THEN** XML contains two `a:r`
- **AND** Data().Axes.CategoryTitleRuns has matching text/styles
