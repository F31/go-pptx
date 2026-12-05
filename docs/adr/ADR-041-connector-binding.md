# ADR-041: 连接符端点绑定

## 状态

已接受（2026-12-04，v2.4 第五批）。

## 背景

v2.4 已能创建连接符，但移动形状时连接符不会跟随。`stCxn`/`endCxn` 是流程图/架构图的结构语义。

## 决策

1. `ConnectorSpec` 追加 `StartShapeID/StartSite`、`EndShapeID/EndSite`；ID=0 表示不绑定该侧。
2. 绑定目标必须是当前 spTree 顶层形状且存在；不存在返回 `ErrNotFound`，校验在 `allocShapeID` 前完成。
3. 写 `p:cNvCxnSpPr/a:stCxn` 与 `a:endCxn`；`idx` 原样写入，不做连接点几何推断。
4. 只提供一侧时只写对应元素；两侧都无则保持 `<p:cNvCxnSpPr/>`。
5. 不做自动路由重算/freeform；失败零残留。

## 后果

- 正向：连接符可跟随客户端对绑定形状的移动/重排。
- 限制：连接点索引由调用方负责；越界索引由客户端处理；无自动路由。
- 验证：单元往返；PowerPoint/WPS/LibreOffice 重存保留 `stCxn`/`endCxn`。
