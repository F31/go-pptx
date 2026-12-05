## ADDED Requirements

### Requirement: Legend manual layout
`ChartSpec/ChartData.LegendLayout` SHALL 写 legend `c:manualLayout`（factor 模式，x/y/w/h）；解析 SHALL 回读。越界或非正宽高 SHALL 返回 ErrInvalidArgument。

#### Scenario: Layout round-trip
- **WHEN** LegendLayout={X:0.65,Y:0.05,Width:0.3,Height:0.2}
- **THEN** XML 含 `xMode="factor"` 和 `x=0.65`
- **AND** Data().LegendLayout 各字段一致
