## Why

v2.3 的图片能力覆盖裁剪/格式/SVG，但没有透明度写侧；`a:blip/a:alphaModFix` 是最小可用的 alpha 调制入口，适合先补齐图片透明度。

## What Changes

- 新增 `PictureShape.SetTransparency(percent)` / `Transparency()`：写/读 `p:blipFill/a:blip/a:alphaModFix@amt`。
- 百分比 0–100；0 为不透明，100 为全透明；amt=(100-percent)*1000。
- 已有 alphaModFix 替换；缺失时插入；失败零残留。
- 校验 NaN/Inf/越界。

本变更 **不包含** alpha mask 几何、图层蒙版、Blip 效果全集、OLE/SmartArt。

## Capabilities

### New Capabilities

- `picture-alpha`: 图片透明度读写。

## Impact

- 公共 API：`PictureShape.SetTransparency` / `Transparency`。
- 内部：复用 `xmlstore`、`setLinkChild`。
- 文档：ADR-048、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：客户端对 alphaModFix 的解释可能受主题/效果影响。
