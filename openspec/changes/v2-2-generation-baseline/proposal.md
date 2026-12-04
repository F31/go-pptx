## Why

go-pptx 在 v2.1.0 已具备字节级保真编辑、确定性保存、表格首版与受限图表/媒体能力，但“从零生成”路径仍不完整：`AddSlide` 只创建空 spTree、`New()` 只有一个 Blank 版式、无公开幻灯片尺寸 API，且每个形状单独提交事务导致批量创建近似 O(n²)。这与 python-pptx 的 `add_slide(layout)` 克隆占位符、可读写 `slide_width/slide_height`、批量构建体验存在明显差距，也阻塞 pdf2pptx 与 TPL-01 的生成主线。现在 v2.8.1 的 DETER/UNIT/TABLE 首批已落地，适合把生成轨道（V2.7 MG0）作为下一个可独立验收的变更。

## What Changes

- 在库内默认模板中新增标准版式（Blank、Title Slide、Title and Content、Two Content），并提供稳定的版式名与占位符元数据。
- 新增可选占位符克隆入口：新建页可复制版式占位符（排除 date/footer/slide number 等 latent 占位符），保持 z-order 并分配新 shape ID；现有 `AddSlide` 默认行为不变。
- 新增幻灯片尺寸 API：读取当前 `p:sldSz`，并允许在 `New` 时通过选项写入自定义尺寸；已有页面后改尺寸显式拒绝。
- 新增批量构建 API：`Slide.NewBatch()` / `Batch.Add*` / `Batch.Commit()`，一次事务提交、失败零残留，首批覆盖 TextBox / AutoShape / Table。
- 扩展创建侧文本规格：`TextBoxSpec` 支持 insets / anchor / wrap / autofit 等 body 属性，`ParagraphSpec` 支持对齐、缩进、行距、段前段后与基础 bullet。
- 同步更新 capability manifest、API 冻结金样、文档与回归测试；新增批量构建基准证据。

本变更为 **v2.2 生成基线**，不包含 v2.3 的 fill/line/background/theme/SVG、v2.4 的 link/group/custom geometry/OLE，也不改变现有 `AddSlide` / `Add*` 的默认行为。

## Capabilities

### New Capabilities

- `slide-authoring`: 默认标准版式、版式占位符克隆与新建页可编辑占位符。
- `slide-sizing`: 幻灯片尺寸读取、创建期设置与范围校验。
- `bulk-shape-authoring`: 单事务批量创建幻灯片形状与线性构建契约。
- `rich-text-authoring`: 创建侧文本框与段落格式控制。

### Modified Capabilities

无。当前 `openspec/specs/` 尚无已登记的主规格，本次全部按新增能力建立增量规格。

## Impact

- 公共 API：`pptx/pages.go`、`pptx/template.go`、`pptx/options.go`、`pptx/create.go`、`pptx/create_pt.go`、`pptx/capability.go`、`pptx/api_surface_test.go`。
- 内部实现：`internal/xmlstore`、`internal/document/text`、`internal/editplan`、`internal/ooxmlns` 的复用；不引入第三方依赖、不新增第二套写路径。
- 文档：`README.md` / `README.zh.md`、`docs/api-reference.md`、`CHANGELOG.md`、后续 release notes；capability schema 仍为 1.0。
- 下游：pdf2pptx（从零生成、批量建页）、TPL-01（模板生成基线）。
- 风险面：占位符克隆的 shape ID 唯一性、批处理原子性与内存峰值、三客户端占位符显示差异。
