## Why

效果写入还缺 innerShdw 与 fillOverlay；且 fillOverlay 颜色必须按 OOXML 包在 solidFill 内。

## What Changes

- 新增 `InnerShadowSpec`、`FillOverlaySpec`。
- 新增 `SetInnerShadow` / `SetFillOverlay` / `Clear*`。
- fillOverlay 写 `a:solidFill` 包裹颜色。
- 读侧兼容 solidFill 包裹的 fillOverlay。

不包含：a14 blur、effectDag、效果动画。

## Capabilities

### New Capabilities

- `inner-shadow-fill-overlay`: 内阴影与填充覆盖写入。

## Impact

- 公共 API：新增 2 个导出类型（导出类型 216）。
- 文档：ADR-087、CHANGELOG、兼容矩阵。
