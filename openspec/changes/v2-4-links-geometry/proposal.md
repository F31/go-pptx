## Why

v2.3 已补齐生成物外观，但生成类客户端仍不能写超链接与自定义几何：`LINK-01` 是 V2.7 P2 的高频缺口，`GEOM-03` 是图片几何裁剪与 pdf2pptx 路径重建的依赖。两者都只动形状级 XML，不需要新 master、OLE 或图表类型扩展，适合作为 v2.4 的第一批。

## What Changes

- 新增超链接写侧：形状 `SetLink`、文本 Run `SetLink`，支持外部 URL（http/https/mailto/tel）与内部页面跳转；写 `a:hlinkClick` 与 slide rels，拒绝 `javascript:`/`file:`/`vbscript:`。
- 新增超链接读侧：`AutoShape.Link`、`PictureShape.Link`、`TextRun.Link` 返回 URL/目标 SlideID/tooltip。
- 新增 `CustomShapeSpec` 与 `Slide.AddCustomShape`：写 `a:custGeom` 的 pathLst（moveTo/lnTo/cubicBezTo/quadBezTo/close），复用现有 `GeomPath`/`PathCommand` DTO。
- 所有写入继续走 `editplan` 单事务；失败不留下 rels 或形状残留。

本变更 **不包含** 分组、连接符、freeform 手势编辑、图表类型扩展、OLE、SmartArt，也不做超链接点击动画。

## Capabilities

### New Capabilities

- `hyperlinks`: 形状与文本 Run 的外部/内部超链接读写。
- `custom-geometry`: 自定义路径形状写入。

### Modified Capabilities

无。

## Impact

- 公共 API：`pptx/hyperlink.go`、`pptx/custom_shape.go`、`pptx/api_surface_test.go`、`pptx/capability.go`。
- 内部：复用 `xmlstore`、`editplan`、`opc` 关系写入，不新增第二套写路径。
- 文档：ADR-037、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：内部页面跳转目标与 rels 相对路径、`a:custGeom` 路径单位在 PowerPoint/WPS/LibreOffice 的差异。
