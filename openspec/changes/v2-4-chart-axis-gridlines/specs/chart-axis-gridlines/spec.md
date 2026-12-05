## ADDED Requirements

### Requirement: Chart axis gridlines
`ChartAxisOptions` SHALL 支持值轴/类别轴主次网格线的颜色、线宽与隐藏。

#### Scenario: Value major gridlines
- **WHEN** ValueMajorGridlines has Line=accent1 Width=12700
- **THEN** XML contains majorGridlines with solidFill and line width
- **AND** Data() returns the gridlines

#### Scenario: No line
- **WHEN** a gridline has NoLine=true
- **THEN** XML contains a:noFill for the line
