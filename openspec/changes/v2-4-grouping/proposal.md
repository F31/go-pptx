## Why

v2.4 已能写超链接与自定义几何，但形状仍不能组合/解散。`GRP-01` 是模板生成与 pdf2pptx 的下一项结构能力：把已有顶层形状包进 `p:grpSp`，保留 z-order 与坐标，并可在需要时还原。

## What Changes

- 新增 `GroupSpec` + `Slide.AddGroup`：按形状 ID 组合顶层形状，生成 `p:grpSp`、分配组 `cNvPr@id`、计算世界包围盒，并保持子坐标不变（chOff/chExt = off/ext）。
- 新增 `GroupShape.Ungroup`：把组内子形状按原 z-order 还原到组所在位置。
- 校验重复/不存在 ID、无形状、零尺寸包围盒；失败零残留。
- 所有写入继续走 `editplan` 单事务。

本变更 **不包含** 连接符写侧、freeform 手势、嵌套组专用 API、SmartArt/OLE/图表类型扩展。

## Capabilities

### New Capabilities

- `grouping`: 顶层形状组合与解散。

### Modified Capabilities

无。

## Impact

- 公共 API：`pptx/group_write.go`、`pptx/shape.go`、`pptx/api_surface_test.go`、`pptx/capability.go`。
- 内部：复用 `xmlstore` 元素切片/补丁与 `shapeXfrmOf`/`worldAffine`。
- 文档：ADR-038、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：组合后子形状句柄路径失效（预期）；组矩阵在客户端重存时可能规范化。
