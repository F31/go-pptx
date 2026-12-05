## ADDED Requirements

### Requirement: Move shape and reroute connectors
`Slide.SetShapePosition` SHALL 更新形状 xfrm off，并在同一事务内重路由绑定到该形状的双端点连接符。缺形状 SHALL 返回 ErrNotFound。

#### Scenario: Move bound shape
- **WHEN** a shape connected by AutoRoute moves
- **THEN** shape off reflects the new position
- **AND** connector xfrm changes in the same revision
