## Why

v2.2.0 已把“从零生成”闭环补齐：标准版式、占位符克隆、尺寸、Batch 与创建侧富文本。但生成物仍主要停留在默认外观：形状不能在建/改时写 fill/line，页面没有背景写入，图片只接受 PNG/JPEG，主题字体/颜色与版式创建缺失，Batch 也不含 Picture/Chart。与 python-pptx 的 `shape.fill` / `shape.line` / `slide.background` / `picture.crop` 相比，这是下一层最影响 pdf2pptx 与真实模板生成的差距；V2.7 也把 `LINE-02` 列为 P0、`BG-01`/`LAYOUT-02`/`THEME-02` 列为 P1。

## What Changes

- 新增形状/线条写侧：`FillSpec`（solid / linear / path gradient、alpha）与 `LineSpec`（width、dash、cap、join、head/tail），覆盖 AutoShape/TextBox 等具有 `a:spPr` 的形状；不写 pattern fill 与效果。
- 新增页面背景：`Slide.SetBackground`、`LayoutRef.SetBackground`、`MasterRef.SetBackground`，支持 solid/gradient/image 与 follow-master 语义。
- 新增图片写入子集：显式矩形裁剪、SVG 主资产 + PNG fallback（安全存储不解析）、格式矩阵 PNG/JPEG/GIF/BMP/TIFF/EMF/WMF/SVG；不隐式重采样。
- 新增主题/版式写侧：`Theme().SetFonts/SetColors`（字体方案 + 12 色）；`Presentation.Master` + `MasterRef.AddLayout` + `RemoveUnusedLayouts`（仅创建/删除版式，不创建新 master）。
- 扩展 Batch：`Batch.AddPicture` / `Batch.AddChart`，与 v2.2 的 slide-local 形状共享一次事务、失败零残留语义。
- 同步 capability、API 金样、文档、ADR 与三客户端矩阵；所有写入继续走 `editplan` 单事务，不引入第二套写路径。

本变更 **不包含** v2.4 的 `LINK-01` / `GRP-01` / `GEOM-03`（自定义几何写入），也不做 pattern fill、效果写入、嵌入字体、SmartArt、公式与 OLE。

## Capabilities

### New Capabilities

- `shape-fill-line`: 形状填充与线条写侧（solid/gradient/alpha、dash/cap/join/arrow）。
- `slide-background`: slide/layout/master 背景与继承语义。
- `image-authoring`: 矩形裁剪、SVG fallback 与图片格式矩阵。
- `theme-layout-authoring`: 主题字体/颜色写入、版式创建与未使用版式清理。
- `batch-media-chart`: Batch Picture/Chart 的单事务扩展。

### Modified Capabilities

无。`openspec/specs/` 仍无主规格，本次按新增能力建立增量规格。

## Impact

- 公共 API：`pptx/style_dto.go`、`pptx/create.go`、`pptx/media_picture.go`、`pptx/pages.go`、`pptx/batch.go`、`pptx/capability.go`、`pptx/api_surface_test.go`。
- 内部：`internal/document/geometry`（fill/line 编码）、`internal/document/media`（格式矩阵/SVG）、`internal/document/style`（主题引用）、`internal/editplan`、`internal/opc`。
- 文档：ADR-036（视觉写入与资源预算）、README、`docs/api-reference.md`、`docs/RELEASE-NOTES-v2.3.0.md`、三客户端矩阵。
- 下游：pdf2pptx（PDF 填充/线条/背景/图片/主题）、模板生成。
- 风险：渐变/透明度、SVG fallback、分组/背景继承在 PowerPoint/WPS/LibreOffice 差异最大；资源预算必须随新能力落地。
