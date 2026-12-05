## ADDED Requirements

### Requirement: Bar grouping is configurable
`ChartSpec.BarGrouping` SHALL 支持空/clustered/stacked/percentStacked，并写入 barChart/bar3DChart 的 `c:grouping`；解析 SHALL 回读。非柱类型或非法值 SHALL 返回 ErrInvalidArgument。

#### Scenario: Stacked bar round-trip
- **WHEN** ChartBar + BarGrouping=stacked
- **THEN** XML 含 `c:grouping val="stacked"`
- **AND** Data().BarGrouping == "stacked"

#### Scenario: Invalid grouping rejected
- **WHEN** ChartPie + BarGrouping=stacked
- **THEN** 返回 ErrInvalidArgument 且不创建 chart Part
