## ADDED Requirements

### Requirement: Area overlay can use a secondary axis
`ChartSpec.AreaSecondaryAxis` SHALL 在 bar+area 组合中让 areaChart 使用第二组 axId，并写隐藏次类别轴/右侧次值轴。解析 SHALL 按 plot axId 推断 AreaSecondaryAxis；非法使用 SHALL 拒绝。

#### Scenario: Area secondary axis round-trip
- **WHEN** bar+area + AreaSecondaryAxis
- **THEN** areaChart 使用第二组 axId，plotArea 有 2 catAx/2 valAx
- **AND** Data().AreaSecondaryAxis == true

#### Scenario: Invalid use rejected
- **WHEN** 无 AreaSeries 或主类型非 bar 却设 AreaSecondaryAxis
- **THEN** 返回 ErrInvalidArgument 且不创建 chart Part
