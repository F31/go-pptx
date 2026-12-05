## Why

AutoRoute 目前只用矩形边界近似，忽略 StartSite/EndSite，连接符端点与 PowerPoint 站点不一致。

## What Changes

- `ConnectorSpec.UseSites`：AutoRoute 时按站点锚定。
- 支持 rect/roundRect 4 站点、ellipse 8 站点。
- SetShapePosition 重路由保留站点模式。
- 自动避障暂缓：PowerPoint 拒收 custGeom 连接符。

不包含：custGeom 连接符、自动避障、未知 preset 站点推断。

## Capabilities

### New Capabilities

- `connector-site-anchors`: 连接符站点精确锚定。

## Impact

- 公共 API：新增 `ConnectorSpec.UseSites` 字段。
- 文档：ADR-084、CHANGELOG、兼容矩阵。
