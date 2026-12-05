## ADDED Requirements

### Requirement: Connectors can bind endpoints to shapes
`ConnectorSpec` SHALL 支持 `StartShapeID/StartSite` 与 `EndShapeID/EndSite`。`AddConnector` SHALL 在目标形状存在时写 `p:cNvCxnSpPr/a:stCxn` / `a:endCxn`；只提供一侧时只写对应元素。目标不存在或为连接符自身 SHALL 返回显式错误且零残留。

#### Scenario: Both endpoints bind
- **WHEN** 连接符指定两个已存在形状 ID 与 site
- **THEN** XML 出现 `a:stCxn id="..." idx="..."` 与 `a:endCxn`
- **AND** 连接符仍可打开/重存

#### Scenario: Missing target rejected
- **WHEN** 目标形状 ID 不存在
- **THEN** 返回 `ErrNotFound`
- **AND** spTree 与 revision 不变
