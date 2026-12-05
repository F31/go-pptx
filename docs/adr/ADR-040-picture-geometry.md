# ADR-040: 图片自定义几何裁剪

## 状态

已接受（2026-12-04，v2.4 第四批）。

## 背景

v2.3 只有矩形 `a:srcRect`；v2.4 已有 `a:custGeom` 编码。pdf2pptx 需要把图片裁成非矩形轮廓。

## 决策

1. `PictureShape.SetCropGeometry(paths []GeomPath)`：非空写 `p:pic/p:spPr/a:custGeom`，空切片写 `a:prstGeom prst="rect"` 重置。
2. 在 `p:spPr` 中替换现有 `a:prstGeom`/`a:custGeom`；无几何时插在 `a:xfrm` 后、填充前，保留 `a:blipFill`/`a:ln`。
3. 路径尺寸回退图片 `a:xfrm` 的 extCX/extCY；复用 `MaxCustomPaths`/`MaxCustomPathCommands` 与 `buildCustGeom` 校验。
4. 失败零残留；无 `p:spPr`、自闭合 spPr、非法路径返回显式错误。
5. 不做 alpha mask、图层蒙版、srcRect 语义变更、图表/OLE。

## 后果

- 正向：图片可用三角/贝塞尔等轮廓裁剪；纯追加 API。
- 限制：客户端对 `p:pic/a:custGeom` 解释可能不同；无 alpha mask。
- 验证：单元往返/重置/零残留；PowerPoint/WPS/LibreOffice 见 `client-compat-matrix-v2.4.md`。
