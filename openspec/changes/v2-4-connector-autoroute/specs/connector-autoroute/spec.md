## ADDED Requirements

### Requirement: Connector auto route
`ConnectorSpec.AutoRoute` SHALL 在创建时由双端点形状计算 connector xfrm 与 flip。缺少任一端点 SHALL 返回 ErrInvalidArgument；目标不存在 SHALL 返回 ErrNotFound。

#### Scenario: Auto route horizontal
- **WHEN** two 1in shapes at x=0 and x=3in are bound
- **THEN** connector off.x == 1in and ext.cx == 2in
