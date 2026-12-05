## ADDED Requirements

### Requirement: OLE objects can be embedded
库 SHALL 提供 `OLEObjectSpec` + `Slide.AddOLEObject`，写 `p:graphicFrame/p:oleObj/p:embed/p:pic`，并创建 OLE Part + image rel + slide rel。`Data` 必须非空，ProgID/尺寸合法；失败零残留。

#### Scenario: OLE object round-trip
- **WHEN** 嵌入有效 .xls 复合文档
- **THEN** 包内出现 embeddings OLE Part、oleObj 与 preview pic
- **AND** PowerPoint/WPS 可打开/重存

#### Scenario: Invalid OLE rejected
- **WHEN** Data 为空或 ProgID/尺寸非法
- **THEN** 返回 ErrInvalidArgument 且不添加形状/Part
