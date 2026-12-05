## ADDED Requirements

### Requirement: Bar plus area overlay
`ChartSpec.AreaSeries` SHALL 在主类型 `ChartBar` 时生成第三个 `areaChart` plot，与 bar/line 共享轴；可与 `LineSeries` 共存。解析/Canonical/SetData SHALL 支持 bar+line+area（最多 3 plot）。

#### Scenario: Bar plus area round-trip
- **WHEN** 创建 bar+area 或 bar+line+area
- **THEN** chart 含 areaChart 与共享 axId
- **AND** `Data().AreaSeries` 保真

#### Scenario: Non-bar area rejected
- **WHEN** 主类型非 bar 且 AreaSeries 非空
- **THEN** 返回 ErrInvalidArgument 且不创建 chart Part
