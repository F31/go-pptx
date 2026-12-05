## Why

v2.3 已能写矩形 `a:srcRect`，v2.4 已能写 `a:custGeom`，但图片仍不能使用自定义几何裁剪。`GEOM-03` 的图片入口是 pdf2pptx 把扫描件/截图裁成非矩形轮廓的直接需求。

## What Changes

- 新增 `PictureShape.SetCropGeometry(paths []GeomPath)`：把 `p:pic/p:spPr` 的 `a:prstGeom` 替换为 `a:custGeom`；空 paths 重置为 `rect`。
- 复用 `CustomShapeSpec` 的路径校验与 `MaxCustomPaths`/`MaxCustomPathCommands` 预算；图片宽高从自身 `a:xfrm` 取。
- 失败零残留，保留 `a:blipFill`/`a:ln` 等其它 `spPr` 子元素。

本变更 **不包含** 图层蒙版、alpha mask、srcRect + custGeom 联合高级裁剪、图表类型扩展/OLE。

## Capabilities

### New Capabilities

- `picture-geometry`: 图片自定义几何裁剪。

## Impact

- 公共 API：`pptx/picture_geometry.go`、`pptx/api_surface_test.go`、`pptx/capability.go`。
- 内部：复用 `buildCustGeom`、`shapeXfrmOf`、`xmlstore`。
- 文档：ADR-040、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：部分客户端对 `p:pic/a:custGeom` 的裁剪解释不同；仅做形状几何，不生成 alpha mask。
