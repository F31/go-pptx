## Context

`p:cxnSp` 已有读侧分类（`OpaqueShape` + `ShapeConnector`），`buildLineFragment` 已覆盖线条样式。缺的是创建入口。

## Decisions

1. **`ConnectorSpec`**：`X/Y/Width/Height`、`Geometry`（line/straightConnector1/bentConnectorN/curvedConnectorN）、`Line *LineSpec`、`Name/AltText/IsDecorative`。
2. **默认线型**：`Line == nil` 时写 1pt 黑色实线，避免不可见连接符；显式 `LineSpec` 复用现有编码。
3. **XML**：`p:cxnSp` + `p:nvCxnSpPr` + `p:spPr/a:xfrm/a:prstGeom` + 可选 `a:ln`；返回 `*OpaqueShape`。
4. **校验**：几何白名单；宽高非负且不同时为零；token 安全。失败不追加元素、revision 不变。
5. **Non-goals**：端点绑定、freeform、组内连接符编辑。
