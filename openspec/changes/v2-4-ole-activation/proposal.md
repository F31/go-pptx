## Why

OLE 已支持嵌入/链接，但无法控制图标显示与链接自动更新。

## What Changes

- `OLEObjectSpec` 追加 `ShowAsIcon` / `LinkManualUpdate`。
- `ShowAsIcon` 写 `p:oleObj@showAsIcon=1`。
- `LinkManualUpdate` 写 `<p:link updateAutomatic="0"/>`；仅链接对象。
- 非法组合（嵌入 + manual）拒绝。

不包含：自定义图标文件、激活动作、嵌入负载解析。

## Capabilities

### New Capabilities

- `ole-activation`: OLE 图标与链接更新策略。

## Impact

- 公共 API：`OLEObjectSpec` 追加 2 个字段。
- 内部：`pptx/ole_write.go`、`scripts/gen_ole`。
- 文档：ADR-073、CHANGELOG、兼容矩阵。
- 风险：客户端可能省略 `updateAutomatic="0"`（默认 false）。
