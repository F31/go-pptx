## ADDED Requirements

### Requirement: Legend entries can be hidden per series
`ChartSpec.LegendHiddenSeries` SHALL 为每个非负索引写 `c:legendEntry`（idx+delete=1）。解析 SHALL 回读；负数索引 SHALL 返回 ErrInvalidArgument。

#### Scenario: Hide one legend entry
- **WHEN** LegendHiddenSeries=[1]
- **THEN** XML 含 `legendEntry` idx=1 delete=1
- **AND** Data().LegendHiddenSeries == [1]

#### Scenario: Negative index rejected
- **WHEN** LegendHiddenSeries=[-1]
- **THEN** 返回 ErrInvalidArgument 且不创建 chart Part
