## Why

连接符已支持端点绑定，但仍需手工给 X/Y/Width/Height；绑定形状后应能自动计算几何。

## What Changes

- `ConnectorSpec` 追加 `AutoRoute bool`。
- AutoRoute=true 时要求双端点，按形状边界与中心连线计算 xfrm、flipH/flipV。
- 忽略传入的 X/Y/Width/Height；缺端点/目标不存在拒绝。
- 不新增公共类型或方法。

不包含：形状移动后自动重路由、避障折线、站点精确锚定。

## Capabilities

### New Capabilities

- `connector-autoroute`：创建期自动路由。

## Impact

- 公共 API：`ConnectorSpec.AutoRoute` 字段。
- 内部：`pptx/connector_write.go`。
- 文档：ADR-072、CHANGELOG、兼容矩阵。
- 风险：路由为矩形边界近似，不按连接站点精确锚定。
