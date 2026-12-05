## ADDED Requirements

### Requirement: 3D bar charts can be created and read
库 SHALL 支持 `ChartBar3D`，构建 `c:view3D` 与 `c:bar3DChart`，写 cat/val 轴。解析/Canonical/SetData SHALL 识别 `bar3DChart`。

#### Scenario: 3D bar round-trip
- **WHEN** AddChart 创建 3D 柱并读回
- **THEN** XML 含 `c:view3D`、`c:bar3DChart` 与轴
- **AND** `Data().Type == ChartBar3D`

#### Scenario: Unknown 3D plot rejected
- **WHEN** 使用未支持的 3D plot 类型
- **THEN** 仍返回 `ErrInvalidArgument`/`ErrUnsupportedFormat`
