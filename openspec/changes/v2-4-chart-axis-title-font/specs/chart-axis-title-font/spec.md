## ADDED Requirements

### Requirement: Axis title font
`ChartAxisOptions.TitleFontSize` / `TitleFontFamily` SHALL 写轴标题 `a:rPr@sz` 与 `a:latin@typeface`；解析 SHALL 回读。字号越界或非法字符 SHALL 返回 ErrInvalidArgument。

#### Scenario: Axis title font round-trip
- **WHEN** CategoryTitle="Quarter", TitleFontSize=11, TitleFontFamily="Arial"
- **THEN** XML 含 `sz="1100"` 和 `a:latin typeface="Arial"`
- **AND** Data().Axes.TitleFontSize == 11
- **AND** Data().Axes.TitleFontFamily == "Arial"
