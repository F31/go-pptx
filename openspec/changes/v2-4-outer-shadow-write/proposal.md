## Why

形状效果目前只读；外阴影是最高频的写侧效果缺口。

## What Changes

- 新增 `ShadowSpec`、`SetShadow`、`ClearShadow`。
- 写 `a:effectLst/a:outerShdw`，保留其它效果。
- 非法参数/effectDag/无 spPr 显式拒绝。

不包含：glow/softEdge/reflection、effectDag、主题效果引用。

## Capabilities

### New Capabilities

- `outer-shadow-write`: 形状外阴影写入与清理。

## Impact

- 公共 API：新增 `ShadowSpec` 类型（导出类型 211）。
- 文档：ADR-085、CHANGELOG、兼容矩阵。
