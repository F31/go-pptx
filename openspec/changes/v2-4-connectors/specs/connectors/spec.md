## ADDED Requirements

### Requirement: Connectors can be created
库 SHALL 提供 `ConnectorSpec` + `Slide.AddConnector`，写 `p:cxnSp` 的直线/折线/曲线连接符，复用 `LineSpec` 的线条样式。返回 `*OpaqueShape`，`Kind()` 为 `ShapeConnector`。几何、尺寸或线型非法时 SHALL 返回显式错误且不追加形状。

#### Scenario: Connector round-trips
- **WHEN** 创建带 2pt 蓝色实线与箭头的 bentConnector3
- **THEN** spTree 出现 `p:cxnSp`，`ShapeConnector` 可读
- **AND** `Line()` 读回宽度/颜色/箭头

#### Scenario: Invalid connector rejected
- **WHEN** geometry 未知或宽高同时为 0
- **THEN** 返回 `ErrInvalidArgument`/`ErrUnsupportedEdit`
- **AND** spTree 与 revision 不变
