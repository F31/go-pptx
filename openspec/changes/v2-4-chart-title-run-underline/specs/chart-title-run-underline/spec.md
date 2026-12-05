## ADDED Requirements

### Requirement: Title run decoration
`ChartTitleRun.Underline` / `Strike` / `SchemeColor` SHALL 写对应 rPr 属性/主题色；解析 SHALL 回读。非法值或 Color+SchemeColor 同时设置 SHALL 返回 ErrInvalidArgument。

#### Scenario: Underline with theme color
- **WHEN** Underline="sng" and SchemeColor="accent1"
- **THEN** XML 含 `u="sng"` 与 `schemeClr val="accent1"`
- **AND** Data().Axes.CategoryTitleRuns[0] 一致
