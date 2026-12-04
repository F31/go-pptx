# go-pptx v2.2.0 Release Notes

> 2026-12-04 · 随 `git tag -s v2.2.0`（SSH 签名）发布
>
> **生成基线：标准版式、占位符克隆、创建期尺寸、单事务 Batch 与创建侧富文本。**
> 纯追加式变更：既有 `AddSlide` / `Add*` 默认行为、EMU 路径与 B1 保真语义均不变。

## Table of Contents

- [版本定位](#版本定位)
- [迁移指南 v2.1.0 → v2.2.0](#迁移指南-v210--v220)
- [关键不变量 v2.1.0 → v2.2.0](#关键不变量-v210--v220)
- [Added](#added)
- [Changed / Fixed](#changed--fixed)
- [Verification](#verification)
- [Client Compatibility](#client-compatibility)
- [Known Limitations](#known-limitations)
- [Feedback](#feedback)

## 版本定位

v2.2.0 把 go-pptx 从“打开模板精确修改”扩展到“从零生成”的完整闭环：

1. **可用的默认版式**：`New()` 内置 Blank、Title Slide、Title and Content、Two Content，
   带稳定英文名与 `p:ph type/idx` 占位符。
2. **可编辑的占位符克隆**：`AddSlideWithPlaceholders` 把版式中的 `p:sp` 占位符复制到新页，
   跳过 date/footer/slideNum，保持 z-order 并重新分配 `cNvPr@id`。
3. **创建期画布尺寸**：`SlideSize` / `SlideSize()` / `WithSlideSize` 读写 `p:sldSz`；
   范围 1–56 英寸，非标准比例写 `custom`。
4. **单事务批量构建**：`Slide.NewBatch` + `AddTextBox/AddAutoShape/AddTable` + `Commit`，
   一次 revision、失败零残留；首批尚未覆盖 Picture/Chart。
5. **创建侧富文本**：`TextBoxSpec.Body` 支持 insets / anchor / wrap / autofit；
   `ParagraphSpec` 支持对齐、缩进、行距、段前后、基础 bullet 与多 Run。

## 迁移指南 v2.1.0 → v2.2.0

**无需改动即可升级**（纯追加式，无签名变更、无默认行为变化）：

1. `AddSlide` 仍创建空 spTree；需要 title/body 占位符时显式使用
   `AddSlideWithPlaceholders`。
2. `New()` 的默认版式数量从 1 个变为 4 个；`Layouts()[0]` 仍是 Blank，顺序稳定。
3. 自定义尺寸使用 `New(WithSlideSize(...))`；已有页面的文档不支持改尺寸，返回
   `ErrUnsupportedEdit`。
4. `Batch` 失败为 sticky：任一 `Add*` 失败后 `Commit` 返回同一错误，整批丢弃。
5. `ParagraphSpec` 的 `Runs` 与 `Text/Style` 互斥；既有 `Text/Style` 简写路径不变。

## 关键不变量 v2.1.0 → v2.2.0

| 项 | v2.1.0 | **v2.2.0** | 结论 |
|---|---:|---:|---|
| 公共 API type 总数 | 179 | **183** | +4（`Batch` / `BatchItemError` / `RunSpec` / `SlideSize`） |
| `// Stable:` 段落数 | 54 | **56** | +2（`Batch` / `SlideSize`） |
| Stable 方法数 | 141 | **149** | +8（Batch 5 + Presentation 2 + Slide 1） |
| `// Experimental:` 段落数 | 0 | **0** | 不变 |
| 错误哨兵数 | 17 | **17** | 不变 |

> 按 ADR-015 流程：新增公开 type/方法均为追加式演化，已同步
> `pptx/api_surface_test.go` 与 `docs/api-reference.md`。

## Added

### 默认标准版式与占位符克隆（SLIDE-02）

- `New()` 生成 4 个标准版式：Blank、Title Slide、Title and Content、Two Content；
  master 的 `p:sldLayoutIdLst`、关系流与 Content Types 同步扩展。
- **`Presentation.AddSlideWithPlaceholders`**（Stable）：克隆版式 `p:sp` 占位符，
  保留 `p:ph type/idx` 与 z-order，清空正文，使用 `allocShapeID()` 分配新 ID；
  date/footer/slideNum 不克隆。
- `AddSlide` 的空 spTree 行为保持不变。

### 创建期画布尺寸（SLIDE-01）

- **`pptx.SlideSize`**（Stable）、**`Presentation.SlideSize()`**（Stable）与
  **`WithSlideSize`**：读取/写入 `p:sldSz`；914400–51206400 EMU 范围；
  16:9 / 4:3 / A4 映射标准类型，其余写 `custom`；已有页面后拒绝修改。

### 单事务批量构建（BULK-01 首批）

- **`Slide.NewBatch`**（Stable）与 **`Batch`**（Stable）：
  `AddTextBox` / `AddAutoShape` / `AddTable` / `Commit` / `Len`。
- Commit 一次 `ApplyPatches` + 一次 revision；错误为 sticky，失败零残留；
  批内 shape ID 唯一且保持调用顺序。
- 基准：`BenchmarkBatchAddTextBox/1000` 约 14.5ms、`/5000` 约 49.7ms（1x，本机）。

### 创建侧富文本（TEXT-04a）

- **`TextBoxSpec.Body`** 与 `TextBoxSpecPt.Body`：复用扩展后的 `BodyProps`——
  内边距 `lIns/tIns/rIns/bIns`、`anchor`、`wrap`、`autofit`
  （none / shrink / shapeToText）。
- **`ParagraphSpec`** 扩展：`Runs []RunSpec` 多 Run、`Align`、`Level`、`Indent`、
  `MarginLeft/Right`、`LineSpacing`、`SpaceBefore/After`、基础 bullet
  （none / char / autoNum）；不支持 buBlip/未知 bullet 显式 `ErrUnsupportedEdit`。
- `BodyProps` 与 `TextFrame.SetBodyProps` 同步扩展解析/写入。

### Capability / 文档 / OpenSpec

- capability 新增 `slide.placeholders`（Supported）、`slide.size`（Supported）、
  `bulk.shape`（Partial）、`text.authoring`（Partial）；schema 仍为
  `go-pptx.capability/1.0`。
- ADR-035（生成基线决策）、`docs/client-compat-matrix-v2.2.md`、
  `docs/RELEASE-NOTES-v2.2.0.md`。
- OpenSpec change `v2-2-generation-baseline`：51/51 tasks complete。

## Changed / Fixed

- `appendSpFragment` 修正默认形状名中 `__SHAPE_ID__` 未被替换的问题（改为替换全部占位符）。
- 修正 `scripts/l3/run_client.sh` 的 `.l3-output` 相对路径（此前写入 `scripts/.l3-output`，
  Windows 侧找不到 `_run_job.ps1`）。
- 新增 `scripts/gen_generation` 与 `scripts/l3/generation_matrix.sh`：
  生成基线样本 → PowerPoint/WPS COM 打开+重存+截图 → LibreOffice PDF/PNG。
- `docs/api-reference.md` 按新增 API 重新生成；README 中英文与 API 金样计数同步。

## Verification

- `go build ./...`
- `go test ./...`
- `go test -tags=corpus ./...`
- `go test -race ./pptx ./internal/opc`
- `go vet ./...`
- `gofmt -l .`
- `scripts/coverage/gate.sh`（PASSED；`internal/document/text` 91.4%）
- API 冻结护栏 `TestAPIFrozen*`（183 types / 56 Stable sections / 149 Stable methods / 17 sentinels）
- js/wasm、wasip1/wasm、linux/arm64、darwin/arm64、windows/amd64 交叉构建
- Batch 基准 `BenchmarkBatchAddTextBox/1000` / `/5000`
- `scripts/perf/smoke.sh`（PASS）

## Client Compatibility

详见 [`docs/client-compat-matrix-v2.2.md`](./client-compat-matrix-v2.2.md)。

- **PowerPoint 16.0**：6/6 样本 `OPEN=ok SAVE=ok`
- **WPS 12.0**：6/6 样本 `OPEN=ok SAVE=ok`
- **LibreOffice 24.2.7.2**：18 份 PDF / 18 张 PNG
- 合计 12/12 打开重存通过；无修复提示、无打开/另存失败
- OCR 抽查确认 Title Slide、Title and Content、Batch 表格与 4:3 尺寸文字实际渲染
- 证据：`.l3-output/generation/`（重存文件、PDF/PNG、日志、SHA256）

## Known Limitations

- `AddSlideWithPlaceholders` 首批仅克隆 `p:sp`（标题/正文/副标题）；图片/图表占位符不克隆。
- 非标准命名空间前缀的用户模板可能因命名空间作用域拒绝克隆。
- Batch 首批不含 Picture/Chart；图片/图表批处理留待后续批次。
- 创建侧不支持 buBlip/未知 bullet；图案填充与效果写入不在本版。
- 三客户端截图已归档且 OCR 抽查通过，但未做像素级人工复核；发布后建议维护者抽查。
- CAP-02 generation 段未实现；capability schema 仍为 1.0。

## Feedback

- Issue tracker: <https://github.com/F31/go-pptx/issues>
- Email: jinfeng105@126.com / jinfeng105@gmail.com
