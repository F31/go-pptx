## ADDED Requirements

### Requirement: Legend border
`ChartSpec/ChartData.LegendBorder` SHALL 写 legend `c:spPr/a:ln`；NoLine SHALL 写 noFill，否则写 solidFill+srgbClr。解析 SHALL 回读。非法颜色/宽度 SHALL 返回 ErrInvalidArgument。

#### Scenario: Border round-trip
- **WHEN** LegendBorder={Width:25400, Color:"FF0000"}
- **THEN** XML 含 `a:ln w="25400"` 和 `srgbClr val="FF0000"`
- **AND** Data().LegendBorder 一致
