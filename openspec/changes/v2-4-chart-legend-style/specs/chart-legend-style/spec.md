## ADDED Requirements

### Requirement: Legend font size and overlay
`ChartSpec.LegendFontSize` SHALL 写 legend txPr 的 defRPr@sz（pt*100），范围 1..400；`LegendOverlay` SHALL 写 overlay val=1/0。解析 SHALL 回读；非法字号 SHALL 返回 ErrInvalidArgument。

#### Scenario: Legend style round-trip
- **WHEN** LegendFontSize=12, LegendOverlay=true
- **THEN** XML 含 `defRPr sz="1200"` 与 `overlay val="1"`
- **AND** Data() 回读相同值

#### Scenario: Invalid font size rejected
- **WHEN** LegendFontSize=0 之外的负数或 401
- **THEN** 返回 ErrInvalidArgument
