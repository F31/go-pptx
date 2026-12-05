## Why

外阴影已可写，但 glow/softEdge/reflection 仍只读。

## What Changes

- 新增 `GlowSpec`、`SoftEdgeSpec`、`ReflectionSpec`。
- 新增 `SetGlow/ClearGlow`、`SetSoftEdge/ClearSoftEdge`、`SetReflection/ClearReflection`。
- 复用 effectLst upsert，保留其它效果。

不包含：innerShdw、fillOverlay、a14 blur、效果动画。

## Capabilities

### New Capabilities

- `effect-pack-write`: glow/softEdge/reflection 写入。

## Impact

- 公共 API：新增 3 个导出类型（导出类型 214）。
- 文档：ADR-086、CHANGELOG、兼容矩阵。
