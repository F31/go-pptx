## ADDED Requirements

### Requirement: Chart legend position is configurable
`ChartSpec.LegendPosition` SHALL 支持空/b/tr/l/r/t，并写 `c:legend/c:legendPos` + `overlay=0`。解析 SHALL 回读；非法值 SHALL 返回 ErrInvalidArgument。

#### Scenario: Legend position round-trip
- **WHEN** 设置 LegendPosition=b
- **THEN** XML 含 `c:legendPos val="b"`
- **AND** Data().LegendPosition == "b"

#### Scenario: Invalid legend position rejected
- **WHEN** LegendPosition=bad
- **THEN** 返回 ErrInvalidArgument 且不创建 chart Part
