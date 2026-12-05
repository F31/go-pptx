## ADDED Requirements

### Requirement: Per-axis title styles
Category/Value/SecondaryValue 轴标题 SHALL 可独立设置字号与字体族；0/空 SHALL 回退共享 `TitleFontSize` / `TitleFontFamily`。解析 SHALL 回读各轴值。

#### Scenario: Per-axis styles round-trip
- **WHEN** CategoryTitleFontSize=10/ValueTitleFontSize=12/SecondaryValueTitleFontSize=9
- **THEN** 三个轴标题分别写 1000/1200/900
- **AND** Data().Axes 对应字段一致
