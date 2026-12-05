## Context

`p:cxnSp/p:nvCxnSpPr/p:cNvCxnSpPr` 是端点绑定容器；现有 `AddConnector` 只写空 `p:cNvCxnSpPr`。

## Decisions

1. `ConnectorSpec` 追加 `StartShapeID/StartSite`、`EndShapeID/EndSite`；ID 为 0 表示不绑定。
2. 绑定目标必须是当前 spTree 顶层形状且存在；绑定 ID 为连接符自身/不存在返回 `ErrInvalidArgument`/`ErrNotFound`。
3. `idx` 原样写入 `a:stCxn@idx`/`a:endCxn@idx`；不对连接点数做几何推断，避免假装知道客户端路由。
4. 只写提供的一侧；两侧都无则保持 `<p:cNvCxnSpPr/>`。
5. 所有校验在 allocShapeID 前完成；失败 revision 不变。
