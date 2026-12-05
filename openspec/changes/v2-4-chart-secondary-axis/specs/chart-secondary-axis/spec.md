## ADDED Requirements

### Requirement: Combo line can use a secondary axis
`ChartSpec.SecondaryAxis` SHALL 在 bar+line 组合中为 lineChart 写第二组 axId，并输出隐藏次类别轴与右侧次值轴。解析/Canonical/SetData SHALL 识别 4 轴组合；非 bar+line SHALL 拒绝。

#### Scenario: Secondary axis round-trip
- **WHEN** bar+line + SecondaryAxis
- **THEN** plotArea 有 2 个 valAx、lineChart 使用第二组 axId
- **AND** `Data().SecondaryAxis == true`

#### Scenario: Invalid use rejected
- **WHEN** 无 LineSeries 或主类型非 bar 却设 SecondaryAxis
- **THEN** 返回 ErrInvalidArgument 且不创建 chart Part
