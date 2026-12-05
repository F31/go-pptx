## ADDED Requirements

### Requirement: Area and radar charts can be created and read
库 SHALL 支持 `ChartArea` / `ChartRadar`，构建 `c:areaChart` / `c:radarChart`，写 cat/val 轴，解析/Canonical/SetData 识别两种类型。

#### Scenario: Area and radar round-trip
- **WHEN** AddChart 创建面积图与雷达图并读回
- **THEN** XML 分别含 `c:areaChart` / `c:radarChart`
- **AND** `Data().Type` 与创建类型一致，且各有轴

#### Scenario: Invalid type remains rejected
- **WHEN** 使用未支持的 plot 类型
- **THEN** 仍返回 `ErrInvalidArgument`/`ErrUnsupportedFormat`
- **AND** 不创建 chart Part
