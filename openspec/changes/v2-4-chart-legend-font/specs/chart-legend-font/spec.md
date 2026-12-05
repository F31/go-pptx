## ADDED Requirements

### Requirement: Legend font family
`ChartSpec.LegendFontFamily` SHALL 写 legend txPr 的 `a:latin@typeface`；解析 SHALL 回读。非法控制字符 SHALL 返回 ErrInvalidArgument。

#### Scenario: Font family round-trip
- **WHEN** LegendFontFamily="Arial"
- **THEN** XML 含 `a:latin typeface="Arial"`
- **AND** Data().LegendFontFamily == "Arial"
