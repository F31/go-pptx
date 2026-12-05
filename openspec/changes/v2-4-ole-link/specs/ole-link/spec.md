## ADDED Requirements

### Requirement: OLE objects can be linked
`OLEObjectSpec.LinkTarget` SHALL 在非空时创建外部 OLE 关系与 `p:link updateAutomatic="1"`，不创建 embeddings Part；`Data` 必须为空。两都为空或同时提供 SHALL 返回 ErrInvalidArgument。

#### Scenario: Linked OLE round-trip
- **WHEN** LinkTarget 指向外部 .xls
- **THEN** slide XML 含 p:link，OLE rel TargetMode=External
- **AND** 包内无对应 embeddings OLE Part

#### Scenario: Invalid target combination
- **WHEN** Data 与 LinkTarget 同时提供
- **THEN** 返回 ErrInvalidArgument 且零残留
