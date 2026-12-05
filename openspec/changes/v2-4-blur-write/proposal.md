## Why

效果写入还缺 `a:blur`，读侧也仍把它归为 unknown。

## What Changes

- 新增 `BlurSpec` 与 `SetBlur/ClearBlur`。
- 写 `a:effectLst/a:blur`。
- 读侧 `a:blur` → `EffectBlur`，解析 radius/grow。

不包含：effectDag、动画、grow 的跨客户端保证。

## Capabilities

### New Capabilities

- `blur-write`: 形状模糊写入与读回。

## Impact

- 公共 API：新增 `BlurSpec`（导出类型 217）。
- 文档：ADR-088、CHANGELOG、兼容矩阵。
