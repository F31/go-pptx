# go-pptx Architecture Baseline

Date: 2026-09-11

> **Update 2026-09-16**: 本基线记录的是抽取起步态。之后已完成 P3 文件拆分、文件名域前缀
> 归一化、以及 v2.0 架构试点（`text_util`/`bind_marker`/`theme_placeholder` 迁出 + 共享
> helper 下沉）。当前包清单与依赖方向见文末 [Update 2026-09-16](#update-2026-09-16)。
> 上文基线表**保留原样**以对照进展，勿当作当前值。

This document records the current architecture before the next refactoring phase. It is a baseline for measuring whether future internal package extraction improves maintainability without changing the public SDK surface.

## Package Layout

Current Go package inventory:

| Package | Role | Go files | Test files |
|---|---:|---:|---:|
| `github.com/F31/go-pptx/v2` | Public SDK facade plus most domain implementation | 41 | 34 |
| `github.com/F31/go-pptx/v2/internal/opc` | OPC package loading, relationships, content types, save planning | 9 | 5 |
| `github.com/F31/go-pptx/v2/internal/xmlstore` | XML scanner, indexed tree, span patch engine | 6 | 5 |
| `github.com/F31/go-pptx/v2/internal/document` | Minimal store interfaces for document edits | 1 | 0 |
| `github.com/F31/go-pptx/v2/internal/editplan` | Single-part and multi-part edit plans | 2 | 2 |
| `github.com/F31/go-pptx/v2/internal/textmap` | Text rune mapping and span location primitives | 1 | 1 |
| `github.com/F31/go-pptx/v2/internal/audioprobe` | Audio container probing | 4 | 1 |
| `github.com/F31/go-pptx/v2/internal/videoprobe` | Video container probing | 4 | 1 |
| `github.com/F31/go-pptx/v2/ir` | Read-only intermediate representation, timing IR, semantic diff | 3 | 3 |
| `github.com/F31/go-pptx/v2/cmd/pptx` | CLI workflow entry point | 12 | 5 |
| `github.com/F31/go-pptx/v2/wasm/check` | Browser/WASM check facade | 1 | 0 |
| `github.com/F31/go-pptx/v2/render` | Rendering placeholder package | 1 | 0 |
| `github.com/F31/go-pptx/v2/scripts/perf/summarize` | Performance summary helper | 1 | 0 |

## Current Dependency Direction

The current dependency direction is mostly clean:

```text
cmd/pptx       -> pptx, ir
wasm/check     -> pptx, ir
ir             -> pptx, internal/xmlstore
pptx           -> internal/document, internal/editplan, internal/textmap,
                  internal/opc, internal/xmlstore, internal/audioprobe, internal/videoprobe
internal/editplan -> internal/document, internal/opc
internal/document -> internal/opc
internal/opc   -> internal/xmlstore
```

The root package is the largest package because it contains both public API and most domain logic. That is acceptable for a Go SDK facade, but it creates pressure on public interfaces and makes implementation-only refactoring harder.

## Root Package Responsibilities

The root package currently owns:

- Public object model: `Presentation`, `Slide`, `Shape`, `TextFrame`, `Paragraph`, `TextRun`.
- Document lifecycle: `New`, `Open`, `OpenReader`, `Save`, `Write`, `Close`.
- Transaction state: staged patches, added/deleted parts, revision, XML document cache.
- Text editing: rich text model, cross-run replacement, plain text replacement, fields.
- Shape model: shape classification, geometry, line/fill/effect reports.
- Tables: logical grid, merge/unmerge, cell text, style subset.
- Charts: chart XML model, workbook synchronization, advanced labels/error bars/trendlines/axes.
- Media: picture/audio/video insertion and relationship management.
- Timing and transitions: audio playback tree, transitions, timing raw access.
- Template binding and clone workflows.
- Capability and validation report construction.

## Current Edit Transaction Rule

Feature code should not directly call `stageAdd`, `stagePatch`, `stageDelete`, or `commit`.

Current boundary:

- `presentation.go` owns the low-level transaction primitives.
- `document_store.go` adapts those primitives to `internal/document` contracts.
- Single-part feature writes use `internal/editplan.SinglePartPatch` through `applySinglePartPatch`.
- Multi-part feature writes use `internal/editplan.MultiPartPlan` through `applyMultiPartPlan`, which restores `pending` on stage failure.

The expected direct references to low-level transaction primitives are therefore limited to `presentation.go` and `document_store.go`.

## Identified Architecture Pressure Points

| Area | Pressure | Preferred Direction |
|---|---|---|
| `Presentation` internals | Feature code touches transaction/cache details indirectly through root helpers | Introduce `internal/document` engine and `PartStore` facade |
| Text replacement | High-risk logic combines text mapping, safety checks, patch construction, and public API result types | Extract implementation-only text map/plan logic to `internal/textmap` |
| `Shape` interface | The interface has grown beyond identity into geometry/style/effect access | Add small capability interfaces before adding more methods |
| Chart implementation | XML read/write/canonical validation/workbook logic is concentrated in large files | **DONE (2026-09-12 ADR-017 r1+r2+r3)**：全部实现层已搬到 `internal/chart`——第一批 3 函数 + 4 常量、第二批 11 值对象 + `Optional[T]`（type alias move，公共 API 零变化）、第三批 parse / build / canonical / validate / fragment / workbook + `xmlUnescape`。**根包同时删除 31 个已无生产调用方的私有 facade**（保留 `chartIsCanonical` / `parseChartSpace` / `buildChartSpaceXML` / `validateChartData` / `nodeText` 等仍有调用方的适配器）。结果：chart.go 1319 → **481** 行、chartfrag.go 262 → **74**、chartbook.go 215 → **107**；白盒测试迁入 `internal/chart`（覆盖率 **91.4%**）；// Stable: 34 / // Experimental: 5 / root type 158 / 17 哨兵 全部锁死；全仓覆盖率维持 **84.4%**；corpus replay 36/36 + perf smoke PASS。**第四批（可选）**：文件归并与 `DefaultWorkbookBuilder` 实现下沉评估 |
| Compatibility evidence | Corpus manifests and smoke reports exist but are not yet indexed into a matrix | Add corpus index/report generation |

## Refactoring Rules

1. Public API stays in root `package pptx` unless an ADR explicitly allows a breaking change.
2. New internal packages must not import the root package.
3. Extract pure implementation first; keep root methods as facade functions.
4. Every migrated path must keep existing tests passing and preserve corpus gold diffs.
5. The first phase is additive and behavior-preserving except for bug fixes guarded by tests.
6. Each refactoring step must remove or avoid hard-coded assumptions when a typed constant, package-level helper, or manifest-driven value already exists.
7. Each refactoring step must delete dead code, unused adapters, stale comments, and obsolete compatibility branches introduced by the migration itself.
8. New abstraction layers must have at least one current caller or a compile-time assertion that proves the intended integration point; otherwise they are deferred.

## Completed First Batch Scope

The first batch intentionally avoids broad file moves:

1. Added this architecture baseline document.
2. Added `internal/document` with minimal document-store interfaces.
3. Extracted text span location primitives to `internal/textmap` and wired `ReplaceText` through them.
4. Added `internal/editplan` with `SinglePartPatch` and `MultiPartPlan`.
5. Migrated production edit paths from direct transaction primitives to plan helpers, including text, shape, transition, timing, table, page, notes, bind, media, chart, clone, and docProps paths.

Success criteria:

```bash
go test -run 'TestReplaceTextSuffixInLaterRunDoesNotCorruptPrefix|TestReplaceTextCrossRunFirstCharacter|TestTextFrameReplaceText' ./...
scripts/gen_corpus/run.sh validate testdata/corpus
```

Current broad verification:

```bash
go test ./...
scripts/gen_corpus/run.sh validate testdata/corpus
python3 -m py_compile scripts/gen_corpus/corpus.py
```

---

## Update 2026-09-16

基线（2026-09-11）之后的进展：P3 根包大文件拆分（ADR-029）、文件名域前缀归一化、
以及 **v2.0 架构试点**（ADR-030）——3 个「零导出/零方法」文件迁出根包，并把跨包
helper 下沉为共享 internal 包。

### 当前包清单

| Package | Role | Go files | Test files |
|---|---:|---:|---:|
| `github.com/F31/go-pptx/v2` | Public SDK facade + domain implementation | 60 | 50 |
| `github.com/F31/go-pptx/v2/internal/opc` | OPC package loading, relationships, content types, save planning | 9 | 11 |
| `github.com/F31/go-pptx/v2/internal/xmlstore` | XML scanner, indexed tree, span patch engine, DOM helpers | 7 | 6 |
| `github.com/F31/go-pptx/v2/internal/chart` | Chart XML model, workbook, canonical validation, fragments | 11 | 4 |
| `github.com/F31/go-pptx/v2/internal/document` | Minimal store interfaces for document edits | 1 | 1 |
| `github.com/F31/go-pptx/v2/internal/editplan` | Single-part and multi-part edit plans | 2 | 2 |
| `github.com/F31/go-pptx/v2/internal/textmap` | Text rune mapping and span location primitives | 1 | 1 |
| `github.com/F31/go-pptx/v2/internal/audioprobe` | Audio container probing | 4 | 1 |
| `github.com/F31/go-pptx/v2/internal/videoprobe` | Video container probing | 4 | 1 |
| `github.com/F31/go-pptx/v2/internal/textutil` | XML patch/escape helpers (v2.0 试点) | 1 | 2 |
| `github.com/F31/go-pptx/v2/internal/bind` | Template marker scan/directive (v2.0 试点) | 1 | 1 |
| `github.com/F31/go-pptx/v2/internal/style` | Placeholder key/class resolution (v2.0 试点) | 1 | 1 |
| `github.com/F31/go-pptx/v2/internal/ooxmlns` | Shared OOXML/OPC namespace URIs | 1 | 0 |
| `github.com/F31/go-pptx/v2/ir` | Read-only intermediate representation, timing IR, semantic diff | 3 | 4 |
| `github.com/F31/go-pptx/v2/cmd/pptx` | CLI workflow entry point | 12 | 5 |
| `github.com/F31/go-pptx/v2/wasm/check` | Browser/WASM check facade | 1 | 1 |
| `github.com/F31/go-pptx/v2/render` | Rendering adapter **interface contract** (M8 RENDER-01; no impl) | 1 | 1 |
| `github.com/F31/go-pptx/v2/scripts/perf/summarize` | Performance summary helper | 1 | 1 |

根包非测试文件：基线 41 → 现 **60**（P3 拆分把 `text`/`bind`/`geomadv`/`format`/`style`
各拆为多文件，新增数大于 3 个试点迁出数，故总数上升）；**平均行数 932 → 353**
（拆分与迁移共同下降），非测试总行数 21,163。

### 当前依赖方向（`go list` 实测，2026-09-16）

```text
pptx           -> internal/{audioprobe, bind, chart, document, editplan, ooxmlns,
                            opc, style, textmap, textutil, videoprobe, xmlstore}
cmd/pptx       -> pptx, ir
wasm/check     -> pptx, ir
render         -> pptx                       # 公共契约；门面不反向依赖 render
ir             -> pptx, internal/xmlstore    # 待 v2.0 改造为只吃 ooxml（ADR-030）
internal/chart -> internal/{ooxmlns, textutil, xmlstore}
internal/style -> internal/{ooxmlns, xmlstore}
internal/bind  -> internal/xmlstore
internal/textutil -> internal/xmlstore
internal/editplan -> internal/{document, opc}
internal/document -> internal/{opc, xmlstore}
internal/opc   -> internal/xmlstore
internal/ooxmlns / textmap / audioprobe / videoprobe -> (无 go-pptx 依赖)
```

规则不变：**internal 不得反向 import 门面**。v2.0 门面收敛后 `pptx/` 为公共
门面；`internal/*` 只依赖更低层。**唯一临时例外**：`internal/engine`（编排层，
承载门面→IR 适配器与 Open/Save 编排，需门面公共句柄）。`internal/ir` 已于
2026-09-17 完成门面解耦（改吃 `internal/document/model` + `xmlstore`；投影
适配器 `ProjectIR` 移入 engine）——R1 由 `internal/archlint`（Step 6）守护。
v2.0 目标态见 [ADR-030](adr/ADR-030-v2-target-architecture.md)。

### 剩余「压力点」处置

基线所列 5 项：`internal/chart` 抽取 **DONE**（ADR-017）；`internal/textmap` **DONE**；
`internal/document` `PartStore` **DONE**（接口 + 编译期断言）；Shape capability 接口
**DONE**（ADR-021）；corpus matrix **DONE**（`testdata/corpus/README.md`，复现
`scripts/l3/run_client.sh`）。
新增压力点：根包仍 60 文件（ADR-030 触发阈值 80，未命中）。

### Update 2026-09-17：v2.0 门面收敛（ADR-030 Step 3）

根包 `package pptx` **整体移入 `pptx/` 子包**——模块根不再含任何 `.go`
文件（`go.mod` / `LICENSE` / `README.md` 为元仓库根）。唯一正式公共导入
路径变为 `github.com/F31/go-pptx/v2/pptx`。

- 迁移：105 个根 `.go`（104 `pptx` + 1 `pptx_test`）`git mv` 入 `pptx/`；
  `assets/audio-speaker.png` 同迁 `pptx/assets/`（`//go:embed` 不能用
  `..`）；`api_surface_test.go` 随包迁移，`addAliasMethods` 解析模块内
  包改以 `..`（模块根）为基准
- 引用更新：24 个 importer（`cmd/pptx`、`wasm/check`、`ir`、`render`、
  `scripts/gen_*`、`pptx/example_test.go`）由 `.../go-pptx` → `.../go-pptx/pptx`
- 测试相对路径：6 个 corpus 测试的 `testdata/corpus` → `../testdata/corpus`
  （`testdata/` 按 ADR-030 目标布局保留在仓库根）
- CI：`scripts/coverage/gate.sh` 门槛项 root → `github.com/F31/go-pptx/v2/pptx=82`；
  `fuzz.yml` 的 4 个 root fuzz 目标 `pkg: '.'` → `'./pptx'`
- 守恒：api_surface golden 零变更（163 type / 40 Stable 段 / 60 符号 /
  131 方法 / 17 哨兵）；`go test ./...` 24/24 + corpus 24；go vet/gofmt
  clean；coverage gate PASS（`pptx` 83.3% ≥ 82）

- **Step 4（同日）**：顶层 `ir/` → `internal/ir`（importer 与 gate 门槛同步；
  实测 85.2%）；`render/` 保留。同日完成**门面解耦**：`FromPresentation`
  投影适配器移入 `internal/engine.ProjectIR`，`internal/ir` 不再 import
  `pptx`（改吃 `internal/document/model` + `xmlstore`）；投影测试随迁 engine

- **Step 5（同日）**：新建 `internal/engine`（编排层起步）——统一 CLI 与
  WASM 的 Inspect/Validate/Capability 核心；`wasm/check` 与
  `cmd/pptx/{inspect,validate,capability}` 改委托（实测 92.3%）；承接
  `ProjectIR` 适配器后 86.6%
- **Step 6（同日）**：新建 `internal/archlint`（std-lib 依赖方向校验），
  CI 经 `go test` 执行；当前模块全合规（临时例外收敛为仅 `internal/engine`）
- **Step 1（同日）**：ooxml 生成管线落地——`scripts/gen/schema`（std-lib
  XSD→Go）+ `internal/ooxml/schema`（Transitional schema，只读投影，100%）。
   输入源更正为 ECMA-376 **Part 4 Transitional**（`schemas.openxmlformats.org`），
   非 Part 1 的 Strict（`purl.oclc.org`）。**格式层真改造（续）**：新增
`internal/ooxml`（`Open`/`Bytes` + `SlideShapes` schema 只读投影），engine
   `ProjectIR` 的形状/文本/表格改由 `pptx.PartBytes` 只读桥 + `ooxml.SlideShapes`
    驱动。**长尾（同日）**：notes/timing/hidden 也改由 `internal/ooxml` 只读投影；
    **图表投影收尾**：`chart.go`（`ChartPartOf`/`ChartData`，slide rels→chart part→
    schema 解码 C_CT_ChartSpace 抽 type/title/categories），engine 不再走门面
    `ChartShape.DataWithDiagnostics()`/`chartShapesByID`——`projectShapes` 全路径
    零门面句柄读取。engine 覆盖率 91.1%，ooxml 覆盖率 92.7%。

当前导入路径：**`github.com/F31/go-pptx/v2/pptx`**（breaking change，
v2.0 一次性迁移）。

## Update 2026-12-04: v2.2 Generation Baseline

v2.2 在公共门面 `pptx/` 增加生成基线，未改变既有分层与事务边界：

- `pptx/template.go`：默认模板从 1 个 Blank 版式扩展为 4 个标准版式
  （Blank / Title Slide / Title and Content / Two Content），master 的
  `p:sldLayoutIdLst` 与关系流同步扩展。
- `pptx/pages.go`：新增 `Presentation.AddSlideWithPlaceholders`；克隆版式
  `p:sp` 占位符，跳过 date/footer/slideNum，重新分配 `cNvPr@id` 并清空正文。
  `AddSlide` 仍创建空 spTree。
- `pptx/slide_size.go`：新增 `SlideSize` / `Presentation.SlideSize` /
  `New(WithSlideSize)`；创建期写入 `p:sldSz`，已有页面后拒绝改尺寸。
- `pptx/batch.go`：新增 `Slide.NewBatch` / `Batch.Add*` / `Batch.Commit`；
  首批覆盖 TextBox/AutoShape/Table，一次 `ApplyPatches` + 一次 commit。
- `pptx/create.go` / `internal/document/text/body.go`：`TextBoxSpec.Body`
  复用扩展后的 `BodyProps`（insets/anchor/wrap/autofit）；`ParagraphSpec`
  支持段落属性、基础 bullet 与多 Run。

上述改动仍遵循 ADR-002/013 的单一写路径：`editplan` 单事务、未修改 Part 字节保留、
revision 递增与解析缓存失效语义不变。新增决策见 `docs/adr/ADR-035-generation-baseline.md`。

## Update 2026-12-04: v2.3 Visual Write

v2.3 在 v2.2 生成基线上追加视觉写入，不改变 editplan 单一写路径：

- `pptx/visual_fill.go`：`FillSpec`/`LineSpec` 与 `Shape.SetFill/SetLine`；solid/linear/path gradient、alpha、dash/cap/join/arrows。
- `pptx/background.go` + `pptx/master.go`：`Slide/LayoutRef/MasterRef.SetBackground`、`MasterRef` 句柄与继承读取。
- `pptx/media_svg.go` + `pptx/media_picture.go`：`PictureSpec.Crop`、格式矩阵扩展、SVG + PNG fallback。
- `pptx/theme_write.go` + `pptx/layout_write.go`：`Theme().SetFonts/SetColors`、`MasterRef.AddLayout`、`RemoveUnusedLayouts`。
- `pptx/batch.go`：`Batch.AddPicture/AddChart` 纳入同一 `MultiPartPlan`，一次 revision、失败零残留。
- `internal/document/media`：GIF/BMP/TIFF/EMF/WMF 头部探测；`internal/document/geometry` 修复真实 OOXML 直接 `spPr` 填充读取（兼容旧 `a:fill` 夹具）。

## Update 2026-12-04: v2.4 Links & Custom Geometry

v2.4 第一批在 v2.3 视觉写入上追加形状级超链接与自定义几何，仍走同一事务路径：

- `pptx/hyperlink.go`：`LinkSpec` + `AutoShape/PictureShape/TextRun.SetLink/Link`；外部 URL 白名单与内部 `pplinksldjump`，slide rels 复用/分配。
- `pptx/custom_shape.go`：`CustomShapeSpec` + `Slide.AddCustomShape`；复用 `GeomPath`/`PathCommand` 写 `a:custGeom`。
- `pptx/create.go`：`buildSpFragmentWithGeom` 抽出几何片段注入点，既有 `AddTextBox/AddAutoShape` 字节不变。
- `pptx/capability.go`：追加 `link.write` / `geometry.custom`。
- 决策与限制见 `docs/adr/ADR-037-links-and-custom-geometry.md`。

## Update 2026-12-04: v2.4 Grouping

- `pptx/group_write.go`：`GroupSpec` + `Slide.AddGroup` 把既有顶层形状原字节包进 `p:grpSp`，组变换用恒等映射；`GroupShape.Ungroup` 原位还原。
- 仅组合/解散，不含连接符/freeform；组合后子形状旧句柄失效。
- 决策见 `docs/adr/ADR-038-grouping.md`。

## Update 2026-12-04: v2.4 Connectors

- `pptx/connector_write.go`：`ConnectorSpec` + `Slide.AddConnector` 写 `p:cxnSp`，复用 `LineSpec`，返回 `OpaqueShape`（`ShapeConnector`）。
- 不写 `stCxn`/`endCxn` 端点绑定；不做 freeform。
- 决策见 `docs/adr/ADR-039-connectors.md`。

## Update 2026-12-04: v2.4 Picture Geometry

- `pptx/picture_geometry.go`：`PictureShape.SetCropGeometry(paths)` 写 `p:pic/p:spPr/a:custGeom`；空路径重置 `rect`。
- 复用 `buildCustGeom` 与图片 `a:xfrm` 尺寸；不生成 alpha mask。
- 决策见 `docs/adr/ADR-040-picture-geometry.md`。

## Update 2026-12-04: v2.4 Connector Binding

- `ConnectorSpec` 追加 `StartShapeID/StartSite`、`EndShapeID/EndSite`。
- `AddConnector` 校验顶层目标形状并写 `p:cNvCxnSpPr/a:stCxn` / `a:endCxn`；不做路由重算。
- 决策见 `docs/adr/ADR-041-connector-binding.md`。

## Update 2026-12-04: v2.4 CustGeom arc/guides

- `internal/document/geometry`：`PathCommand` 新增 arcTo 的 `WR/HR/StartAngle/SwingAngle` 并解析。
- `pptx/custom_shape.go`：`CustomShapeSpec.Guides` 写 `a:gdLst`；arcTo 写 `a:arcTo`；新增 `MaxCustomGuides`。
- 不做公式求值；决策见 `docs/adr/ADR-042-custom-arc-guides.md`。

## Update 2026-12-04: v2.4 Doughnut Chart

- `internal/chart/types.go`：追加 `ChartDoughnut`（String=doughnut，PlotElement=doughnutChart）。
- `internal/chart/build.go`：构建 `<c:doughnutChart>` + `holeSize=50`，不写轴。
- `internal/chart/parse.go` / `canonical.go` / `frag.go`：识别/校验 doughnut。
- 决策见 `docs/adr/ADR-043-chart-doughnut.md`。

## Update 2026-12-04: v2.4 Area/Radar Charts

- `internal/chart/types.go`：追加 `ChartArea` / `ChartRadar`。
- `internal/chart/build.go`：areaChart（standard）与 radarChart（marker），均写 cat/val 轴。
- `parse.go` / `canonical.go` / `frag.go` 同步识别与校验。
- 决策见 `docs/adr/ADR-044-chart-area-radar.md`。

## Update 2026-12-04: v2.4 3D Bar Chart

- `internal/chart/types.go`：追加 `ChartBar3D`。
- `internal/chart/build.go`：`view3D` + `bar3DChart`（clustered、shape=box）。
- `parse.go` / `canonical.go` / `frag.go`：识别/校验 bar3DChart 与 view3D。
- 决策见 `docs/adr/ADR-045-chart-bar3d.md`。

## Update 2026-12-04: v2.4 Scatter Chart

- `internal/chart/types.go`：追加 `ChartScatter` 与 `ChartSeries.XValues`。
- `internal/chart/build.go`：scatterChart + xVal/yVal + 两个 valAx。
- `internal/chart/parse.go` / `canonical.go` / `workbook.go`：散点读写与 A 列 X 值。
- 决策见 `docs/adr/ADR-046-chart-scatter.md`。

## Update 2026-12-04: v2.4 Bubble Chart

- `internal/chart/types.go`：追加 `ChartBubble` 与 `ChartSeries.BubbleSizes`。
- `internal/chart/build.go`：bubbleChart + xVal/yVal/bubbleSize + 两个 valAx。
- `parse.go` / `canonical.go` / `frag.go`：气泡读写与校验。
- 决策见 `docs/adr/ADR-047-chart-bubble.md`。

## Update 2026-12-04: v2.4 Picture Transparency

- `pptx/picture_alpha.go`：`PictureShape.SetTransparency/Transparency` 写读 `a:blip/a:alphaModFix`。
- 不做 alpha mask 几何；决策见 `docs/adr/ADR-048-picture-alpha.md`。

## Update 2026-12-04: v2.4 Freeform

- `pptx/freeform.go`：`FreeformSpec` + `Slide.AddFreeform` 自动包围盒/平移并复用 AddCustomShape。
- 仅直线段；曲线/圆弧用 AddCustomShape。
- 决策见 `docs/adr/ADR-049-freeform.md`。

## Update 2026-12-04: v2.4 Smooth Freeform

- `FreeformSpec.Smooth`：Catmull-Rom 转 cubicBezTo，开放/闭合路径。
- 复用 AddFreeform 的包围盒/平移与 AddCustomShape 事务。
- 决策见 `docs/adr/ADR-050-freeform-smooth.md`。

## Update 2026-12-04: v2.4 Freeform Tension

- `FreeformSpec.Tension`：Catmull-Rom 控制点缩放 `(1-Tension)/6`。
- 决策见 `docs/adr/ADR-051-freeform-tension.md`。

## Update 2026-12-04: v2.4 Bar+Line Combo

- `ChartSpec/ChartData.LineSeries`：柱主图 + 折线叠加。
- `internal/chart/build.go`：series offset 写工作簿列，plotArea 双 plot 共享轴。
- `parse.go` / `canonical.go`：读取/校验 bar+line 双 plot。
- 决策见 `docs/adr/ADR-052-chart-combo.md`。

## Update 2026-12-04: v2.4 Combo Secondary Axis

- `ChartSpec/ChartData.SecondaryAxis`：bar+line 的折线使用第二组 axId。
- `build.go`：隐藏次类别轴 + 右侧次值轴；`parse.go` 以 valAx 数推断。
- 决策见 `docs/adr/ADR-053-chart-secondary-axis.md`。

## Update 2026-12-04: v2.4 Bar+Area Combo

- `ChartSpec/ChartData.AreaSeries`：柱主图 + 面积叠加（可与 line 共存）。
- Canonical 允许最多 3 plot（bar + line/area）。
- 决策见 `docs/adr/ADR-054-chart-combo-area.md`。

## Update 2026-12-04: v2.4 Bar Grouping

- `ChartSpec/ChartData.BarGrouping`：clustered/stacked/percentStacked。
- build/parse 写读 `c:grouping`；仅 bar/bar3D 有效。
- 决策见 `docs/adr/ADR-055-chart-bar-grouping.md`。

## Update 2026-12-04: v2.4 Area Secondary Axis

- `ChartSpec/ChartData.AreaSecondaryAxis`：area overlay 使用第二组 axId。
- `build.go`：任一 secondary 标志写次轴；`parse.go` 按 plot axId 推断。
- 决策见 `docs/adr/ADR-056-chart-area-secondary-axis.md`。

## Update 2026-12-04: v2.4 Freeform Simplify

- `FreeformSpec.SimplifyTolerance`：RDP 简化后再走 Smooth/Tension。
- 决策见 `docs/adr/ADR-057-freeform-simplify.md`。

## Update 2026-12-04: v2.4 OLE Embed

- `pptx/ole_write.go`：`OLEObjectSpec` + `Slide.AddOLEObject` 写 graphicFrame/oleObj/embed/preview pic。
- OLE Part 按 ProgID 选扩展/内容类型；OLE/image rels 同事务。
- 决策见 `docs/adr/ADR-058-ole-embed.md`。

## Update 2026-12-04: v2.4 Linked OLE

- `OLEObjectSpec.LinkTarget`：外部 OLE rel + `p:link updateAutomatic="1"`，不建 embeddings Part。
- 决策见 `docs/adr/ADR-059-ole-link.md`。

## Update 2026-12-04: v2.4 Chart Legend

- `ChartSpec/ChartData.LegendPosition`：b/tr/l/r/t。
- build/parse/canonical 写读校验 `c:legend`。
- 决策见 `docs/adr/ADR-060-chart-legend.md`。

## Update 2026-12-04: v2.4 Legend Entries

- `ChartSpec/ChartData.LegendHiddenSeries`：逐系列 legendEntry delete=1。
- 决策见 `docs/adr/ADR-061-chart-legend-entries.md`。

## Update 2026-12-04: v2.4 Legend Style

- `ChartSpec/ChartData.LegendFontSize` / `LegendOverlay`：txPr defRPr@sz 与 overlay。
- 决策见 `docs/adr/ADR-062-chart-legend-style.md`。

## Update 2026-12-04: v2.4 Legend Font

- `ChartSpec/ChartData.LegendFontFamily`：legend txPr `a:latin@typeface`。
- 决策见 `docs/adr/ADR-063-chart-legend-font.md`。

## Update 2026-12-05: v2.4 Axis Title

- `ChartAxisOptions.CategoryTitle` / `ValueTitle`：catAx/valAx `c:title`。
- 决策见 `docs/adr/ADR-064-chart-axis-title.md`。

## Update 2026-12-05: v2.4 Axis Title Font

- `ChartAxisOptions.TitleFontSize` / `TitleFontFamily`：轴标题 `a:rPr` 字号与 `a:latin`。
- 决策见 `docs/adr/ADR-065-chart-axis-title-font.md`。

## Update 2026-12-05: v2.4 Axis Title Rotation

- `ChartAxisOptions.CategoryTitleRotation` / `ValueTitleRotation`：轴标题 `a:bodyPr@rot`。
- 决策见 `docs/adr/ADR-066-chart-axis-title-rotation.md`。

## Update 2026-12-05: v2.4 Legend Layout

- `ChartLegendLayout` + `LegendLayout`：legend manualLayout factor 布局。
- 决策见 `docs/adr/ADR-067-chart-legend-layout.md`。

## Update 2026-12-05: v2.4 Secondary Axis Title

- `ChartAxisOptions.SecondaryValueTitle` / `SecondaryValueTitleRotation`：次值轴标题。
- 决策见 `docs/adr/ADR-068-chart-secondary-title.md`。

## Update 2026-12-05: v2.4 Legend Border

- `ChartLegendBorder` + `LegendBorder`：legend `spPr/ln` 实线或 noLine。
- 决策见 `docs/adr/ADR-069-chart-legend-border.md`。

## Update 2026-12-05: v2.4 Legend Fill

- `ChartLegendFill` + `LegendFill`：legend `spPr` 直接填充。
- 决策见 `docs/adr/ADR-070-chart-legend-fill.md`。

## Update 2026-12-05: v2.4 Per-Axis Title Styles

- `Category/Value/SecondaryValueTitleFontSize` + `...FontFamily`：按轴覆盖。
- 决策见 `docs/adr/ADR-071-chart-axis-title-per-axis.md`。

## Update 2026-12-05: v2.4 Connector AutoRoute

- `ConnectorSpec.AutoRoute`：创建期由双端点形状计算 xfrm/flip。
- 决策见 `docs/adr/ADR-072-connector-autoroute.md`。

## Update 2026-12-05: v2.4 OLE Activation

- `OLEObjectSpec.ShowAsIcon` / `LinkManualUpdate`：OLE 图标与链接更新策略。
- 决策见 `docs/adr/ADR-073-ole-activation.md`。

## Update 2026-12-05: v2.4 Axis Title Runs

- `ChartTitleRun` + 三组轴标题 Runs：轴标题富文本。
- 决策见 `docs/adr/ADR-074-chart-axis-title-runs.md`。

## Update 2026-12-05: v2.4 Title Run Decoration

- `ChartTitleRun.Underline` / `Strike` / `SchemeColor`：run 装饰与主题色。
- 决策见 `docs/adr/ADR-075-chart-title-run-decoration.md`。

## Update 2026-12-05: v2.4 Line Secondary Series

- `ChartSpec/ChartData.SecondaryLineSeries`：折线图次坐标轴系列。
- 决策见 `docs/adr/ADR-076-chart-line-secondary.md`。

## Update 2026-12-05: v2.4 Bar Secondary Series

- `ChartSpec/ChartData.SecondaryBarSeries`：柱状图次坐标轴系列。
- 决策见 `docs/adr/ADR-077-chart-bar-secondary.md`。

## Update 2026-12-05: v2.4 Shape Position Reroute

- `Slide.SetShapePosition` + 绑定连接符重路由。
- 决策见 `docs/adr/ADR-078-shape-position-reroute.md`。

## Update 2026-12-05: v2.4 Secondary Category Title

- `ChartAxisOptions.SecondaryCategoryTitle` / `...Rotation`：次类别轴标题。
- 决策见 `docs/adr/ADR-079-chart-secondary-category-title.md`。

## Update 2026-12-05: v2.4 Chart Title Runs

- `ChartSpec/ChartData.TitleRuns`：主图表标题富文本。
- 决策见 `docs/adr/ADR-080-chart-title-runs.md`。

## Update 2026-12-05: v2.4.2 Freeform Least Squares

- `FreeformSpec.LeastSquares`：打开点序列分段三次贝塞尔最小二乘拟合。
- 决策见 `docs/adr/ADR-081-freeform-least-squares.md`。

## Update 2026-12-05: v2.4.2 Guide Formula Eval

- `EvalGeomFormula`：解析 `a:gd@fmla` 前缀公式。
- 决策见 `docs/adr/ADR-082-geom-formula-eval.md`。


## Update 2026-12-05: v2.4.2 Table Diagonals + Style ID

- `CellBordersSpec.TlToBr/BlToTr` 写 `a:lnTlToBr/a:lnBlToTr`。
- `TableSpec.StyleID` 写标准 `a:tblPr/a:tableStyleId`。
- 决策见 `docs/adr/ADR-083-table-diagonals-style-id.md`。


## Update 2026-12-05: v2.4.2 Connector Site Anchors

- `ConnectorSpec.UseSites`：AutoRoute 按 rect/roundRect/ellipse 站点锚定。
- 自动避障暂缓：PowerPoint 16 拒收 `p:cxnSp` 内 `a:custGeom`。
- 决策见 `docs/adr/ADR-084-connector-site-anchors.md`。


## Update 2026-12-05: v2.4.2 Outer Shadow Write

- `ShadowSpec` + `SetShadow` / `ClearShadow`：写 `a:effectLst/a:outerShdw`。
- 决策见 `docs/adr/ADR-085-outer-shadow-write.md`。


## Update 2026-12-05: v2.4.2 Glow / SoftEdge / Reflection

- `SetGlow` / `SetSoftEdge` / `SetReflection` 写 `a:effectLst`。
- 决策见 `docs/adr/ADR-086-glow-softedge-reflection-write.md`。


## Update 2026-12-05: v2.4.2 Inner Shadow + Fill Overlay

- `SetInnerShadow` / `SetFillOverlay` 写 `a:effectLst`。
- fillOverlay 颜色包 `a:solidFill`（PowerPoint 拒收直接颜色）。
- 决策见 `docs/adr/ADR-087-inner-shadow-fill-overlay.md`。


## Update 2026-12-05: v2.4.2 Blur

- `SetBlur` / `ClearBlur` 写 `a:effectLst/a:blur`；读侧归为 `EffectBlur`。
- 决策见 `docs/adr/ADR-088-blur-write.md`。


## Update 2026-12-05: v2.4.3 Area+Line Combo

- `ChartArea` 支持 `LineSeries` 叠加与 `SecondaryAxis`。
- 决策见 `docs/adr/ADR-089-area-line-combo.md`。


## Update 2026-12-05: v2.4.3 Series Data Labels

- `ChartSeries.DataLabel` 写/读 `c:ser/c:dLbls`；主系列 + 常见 overlay，位置按图表类型限制。
- 决策见 `docs/adr/ADR-090-series-data-labels.md`。


## Update 2026-12-05: v2.4.3 Chart Series Style

- `ChartSeries.Style` 写/读 `c:ser/c:spPr` 纯色填充与线条。
- 决策见 `docs/adr/ADR-091-chart-series-style.md`。


## Update 2026-12-05: v2.4.3 Chart Series Marker

- `ChartSeries.Marker` 写/读 `c:ser/c:marker`。
- 决策见 `docs/adr/ADR-092-chart-series-marker.md`。


## Update 2026-12-05: v2.4.3 Chart Axis Gridlines

- `ChartAxisOptions` 支持值轴/类别轴主次网格线。
- 决策见 `docs/adr/ADR-093-chart-axis-gridlines.md`。


## Update 2026-12-05: v2.4.3 Chart Axis Number Format

- `ChartAxisOptions` 支持值轴/类别轴/次值轴 `numFmt`。
- 决策见 `docs/adr/ADR-094-chart-axis-number-format.md`。


## Update 2026-12-05: v2.4.4 OPC Actual Read Budget

- `Budget.MaxTotalBytes` 增加实际累计读取约束。
- 决策见 `docs/adr/ADR-095-opc-actual-read-budget.md`。


## Update 2026-12-05: v2.4.4 Performance/Usability

- raw data descriptor 直通、组合路径栈、图表单次遍历、`PartBytesErr`。
- 决策见 `docs/adr/ADR-096-perf-usability-hardening.md`。


## Update 2026-12-05: v2.4.4 Chart Conversion + Table Batch Styles

- `ChartDataFromSpec` / `ChartSpecFromData`。
- `TableShape.EffectiveCellStyles` 批量样式解析。


## Update 2026-12-05: v2.4.4 Save Write Stats

- `SaveReport` 增加 raw/streamed/patched/new 计数。
