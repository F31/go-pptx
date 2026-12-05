## ADDED Requirements

### Requirement: Secondary category title
`ChartAxisOptions.SecondaryCategoryTitle` SHALL 写第二个 catAx 标题并将 delete 置 0；解析 SHALL 回读。无次轴却设置 SHALL 返回 ErrInvalidArgument。

#### Scenario: Secondary category title
- **WHEN** SecondaryAxis=true and SecondaryCategoryTitle="Right"
- **THEN** second catAx has delete=0 and title Right
- **AND** Data().Axes.SecondaryCategoryTitle == "Right"
