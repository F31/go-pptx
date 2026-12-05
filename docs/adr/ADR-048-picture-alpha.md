# ADR-048: 图片透明度

## 状态

已接受（2026-12-04，v2.4 第十二批）。

## 背景

图片已有裁剪/格式/SVG/几何裁剪，但没有透明度写侧；`a:blip/a:alphaModFix` 是最小可用的 alpha 调制入口。

## 决策

1. `PictureShape.SetTransparency(percent float64)` / `Transparency()`；percent 0=不透明，100=全透明。
2. `amt = round((100-percent)*1000)`；在 `p:pic/p:blipFill/a:blip` 内替换/插入 `a:alphaModFix`。
3. 自闭合 blip 展开；非法值（NaN/Inf/越界）返回 `ErrInvalidArgument`，失败零残留。
4. 不新增 AddPicture 字段，保持既有签名。
5. 不做 alpha mask 几何/图层蒙版/Blip 效果全集。

## 后果

- 正向：图片透明度可写可读；纯追加方法。
- 限制：alphaModFix 与主题效果可能叠加；不是几何 mask。
- 验证：单元往返/非法值；PowerPoint/WPS/LibreOffice 重存保留 `amt="65000"`（35% 透明）。
