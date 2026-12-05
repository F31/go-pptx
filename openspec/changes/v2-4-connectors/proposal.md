## Why

v2.4 已能组合/解散形状与写自定义路径，但连接符仍只能读。`GRP-01` 的连接符写侧是流程图/架构图生成的最小缺口；它只需 `p:cxnSp` 与既有线条编码，不需要新关系或 Part。

## What Changes

- 新增 `ConnectorSpec` + `Slide.AddConnector`：写直线/折线/曲线连接符，复用 `LineSpec` 的线宽、颜色、dash/cap/join/箭头。
- 连接符返回 `*OpaqueShape`（`ShapeConnector`），可直接用已提升的 `SetLine`/`Line`/`Bounds`。
- 校验几何 token、负尺寸、零长度；失败零残留。
- 所有写入继续走 `editplan` 单事务。

本变更 **不包含** 连接点绑定（`stCxn`/`endCxn`）、freeform 手势编辑、组内连接符专用 API、OLE/SmartArt/图表类型扩展。

## Capabilities

### New Capabilities

- `connectors`: 连接符写侧。

### Modified Capabilities

无。

## Impact

- 公共 API：`pptx/connector_write.go`、`pptx/api_surface_test.go`、`pptx/capability.go`。
- 内部：复用 `buildLineFragment`、`xmlstore` 与现有形状 ID 分配。
- 文档：ADR-039、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：连接符默认线型与客户端主题线型差异；未绑定端点时移动形状不会自动跟随。
