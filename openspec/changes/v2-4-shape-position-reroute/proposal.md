## Why

连接符支持创建期 AutoRoute，但形状移动后不会跟随；也缺少公开的形状定位 API。

## What Changes

- 新增 `Slide.SetShapePosition(id, x, y)`。
- 更新顶层形状 xfrm off，并在同一事务内重路由绑定到该形状的连接符。
- 连接符按矩形边界近似重算 xfrm/flip；缺形状返回 ErrNotFound，无残留。

不包含：尺寸修改、旋转/缩放、避障折线、站点精确锚定。

## Capabilities

### New Capabilities

- `shape-position-reroute`: 形状定位与连接符重路由。

## Impact

- 公共 API：新增 1 个 Stable 方法；Stable 方法 181→182。
- 内部：`pptx/shape_position.go`、`pptx/connector_write.go`。
- 文档：ADR-078、CHANGELOG、兼容矩阵、API 计数。
- 风险：仅顶层形状；连接符为矩形边界近似。
