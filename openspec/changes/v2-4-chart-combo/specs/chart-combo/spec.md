## ADDED Requirements

### Requirement: Bar plus line combo charts
`ChartSpec.LineSeries` SHALL 在主类型为 `ChartBar` 时生成第二个 lineChart plot，与 bar 共享 cat/val 轴。解析/Canonical/SetData SHALL 支持该双 plot；非 bar 主类型或长度不匹配 SHALL 返回 `ErrInvalidArgument`。

#### Scenario: Combo round-trip
- **WHEN** 创建 bar + line 组合并读回
- **THEN** chart 含 barChart 与 lineChart，两个 axId 共享
- **AND** `Data().LineSeries` 保真

#### Scenario: Non-bar combo rejected
- **WHEN** 主类型为 pie 且 LineSeries 非空
- **THEN** 返回 `ErrInvalidArgument` 且不创建 chart Part
