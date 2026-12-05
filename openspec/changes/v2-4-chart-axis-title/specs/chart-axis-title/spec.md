## ADDED Requirements

### Requirement: Axis titles
`ChartAxisOptions.CategoryTitle` SHALL 写类别轴（或散点/气泡 X 轴）标题；`ValueTitle` SHALL 写值轴（或 Y 轴）标题。解析 SHALL 回读。非法 XML 字符 SHALL 返回 ErrInvalidArgument。

#### Scenario: Category and value titles round-trip
- **WHEN** CategoryTitle="Quarter" and ValueTitle="Revenue"
- **THEN** XML 含两个 `c:title`
- **AND** Data().Axes.CategoryTitle == "Quarter"
- **AND** Data().Axes.ValueTitle == "Revenue"
