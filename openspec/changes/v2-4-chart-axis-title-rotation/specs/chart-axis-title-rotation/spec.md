## ADDED Requirements

### Requirement: Axis title rotation
`ChartAxisOptions.CategoryTitleRotation` / `ValueTitleRotation` SHALL 写对应轴标题 `a:bodyPr@rot`；解析 SHALL 回读。越界 SHALL 返回 ErrInvalidArgument。

#### Scenario: Value title -90
- **WHEN** ValueTitle="Revenue" and ValueTitleRotation=-90
- **THEN** XML 含 `rot="-5400000"`
- **AND** Data().Axes.ValueTitleRotation == -90
