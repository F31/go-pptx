## ADDED Requirements

### Requirement: Legend fill
`ChartSpec/ChartData.LegendFill` SHALL 写 legend `c:spPr` 的直接填充；NoFill SHALL 写 noFill，否则 solidFill+srgbClr。解析 SHALL 回读。非法颜色 SHALL 返回 ErrInvalidArgument。

#### Scenario: Fill with border
- **WHEN** LegendFill={Color:"FFFF00"} and LegendBorder={Width:25400,Color:"FF0000"}
- **THEN** 单个 `c:spPr` 同时含黄色 solidFill 与红色 `a:ln`
- **AND** Data().LegendFill / LegendBorder 一致
