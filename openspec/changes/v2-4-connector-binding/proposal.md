## Why

v2.4 已能创建连接符，但连接符没有端点绑定，移动形状时不会跟随。`stCxn`/`endCxn` 是流程图/架构图生成的最后一段结构语义。

## What Changes

- 扩展 `ConnectorSpec`：`StartShapeID`/`StartSite`、`EndShapeID`/`EndSite`。
- `Slide.AddConnector` 校验目标形状存在且非本连接符，写 `p:cNvCxnSpPr/a:stCxn` 与 `a:endCxn`。
- 端点可只写一侧；未提供则不写对应元素。
- 失败零残留，保持既有 `LineSpec` 与几何行为不变。

本变更 **不包含** freeform、自动路由重算、连接点几何索引计算、OLE/图表类型扩展。

## Capabilities

### New Capabilities

- `connector-binding`: 连接符端点绑定。

## Impact

- 公共 API：`pptx/connector_write.go`、`pptx/api_surface_test.go`、`pptx/capability.go`。
- 文档：ADR-041、README、CHANGELOG、兼容矩阵。
- 风险：客户端可能按连接点索引重排线型；索引越界由客户端处理。
