## ADDED Requirements

### Requirement: OLE activation options
`ShowAsIcon` SHALL 写 `p:oleObj@showAsIcon=1`；`LinkManualUpdate` SHALL 对链接对象写 `p:link@updateAutomatic=0`。嵌入对象使用 manual SHALL 返回 ErrInvalidArgument。

#### Scenario: Manual linked OLE
- **WHEN** LinkTarget set and LinkManualUpdate=true
- **THEN** XML 含 `updateAutomatic="0"`
- **AND** no embed part is added
