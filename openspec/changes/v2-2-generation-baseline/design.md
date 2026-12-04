## Context

v2.1.0 的编辑底座已经稳定：`xmlstore` 保存原始字节跨度，公共修改经 `editplan` 单事务提交，`SaveReport` 声明未修改 Part 的字节保真，`DETER-01` 固定确定性输出。生成侧的主要缺口集中在 V2.7 MG0：

- `pptx/pages.go:319` 的 `buildSlideXML()` 只创建空 spTree，新页没有可编辑占位符；
- `pptx/template.go` 的默认模板只有一个 Blank 版式；
- `pptx/media_audio.go:501` 的 `slideSize()` 是私有读取，没有公开设置入口；
- `pptx/create.go:97` 的 `appendSpFragment()` 每个对象都整页解析/补丁并提交，`pptx/presentation.go:509` 在每个 commit 后清空解析缓存，批量创建近似 O(n²)；
- `TextBoxSpec` / `ParagraphSpec` 只覆盖最基本文本，创建侧没有 body/paragraph/run 精细控制。

python-pptx 的 `slides.add_slide(layout)` 会克隆版式占位符，`slide_width/slide_height` 可读写，这些是生成型用户的第一条路径。本设计只对齐这一条生成基线，不改变保真编辑主线。

## Goals / Non-Goals

**Goals:**

- `New()` 自带可用的标准版式，新页可克隆并编辑 title/body 占位符。
- 幻灯片尺寸可在创建期读取/设置并写回 `p:sldSz`。
- 单页批量创建形状只提交一次事务，耗时随对象数近线性增长。
- 创建侧文本框与段落支持基础但明确的 body/paragraph/run 格式。
- 所有新增 API 走既有 `editplan` 写路径，保持 B1/S1 保真断言与 API 冻结流程。

**Non-Goals:**

- 不做 fill/line/effect/background/theme 写入（v2.3 `LINE-02` / `FILL-01` / `BG-01` / `THEME-02`）。
- 不做 link/group/custom geometry/SVG/裁剪（v2.4 `LINK-01` / `GRP-01` / `GEOM-03` / `IMAGE-02`）。
- 不做母版/版式的任意创建与删除（v2.3 `LAYOUT-02` 的完整范围）；本变更只提供库内标准版式。
- 不改变 `AddSlide`、`AddTextBox`、`AddAutoShape`、`AddTable` 的默认行为，只追加 API。
- 不做图案填充、效果写入、嵌入字体、SmartArt、公式、全量图表类型。
- 不新增第三方依赖；不引入第二套 XML 写路径。

## Decisions

### 1. 标准版式由库代码生成，使用稳定英文名

在 `minimalTemplateParts()` 中增加 slideLayout Parts 及其关系流，至少提供 Blank、Title Slide、Title and Content、Two Content。每个版式使用独立 XML、`p:sldLayoutIdLst` 唯一 ID、`p:ph type/idx` 元数据，并在 `Presentation.Layouts()` 中按稳定顺序返回。

**理由：** 不依赖外部模板资产，保持 Apache-2.0 分发与零依赖；稳定名称让调用方无需解析 XML 即可选定版式。
**备选：** 让用户自带模板。放弃作为默认体验，但 `WithNewTemplate` 仍保留该路径。

### 2. 占位符克隆是显式入口，不改变 AddSlide 默认行为

新增 `Presentation.AddSlideWithPlaceholders(layout)`（或等价的显式 Option）。实现为：遍历版式 spTree，筛选带 `p:ph` 且非 date/footer/slideNum 的 `p:sp`，复制为页面顶层形状并在 `p:ph` 中保留 type/idx；清空 txBody 文本；用 `allocShapeID()` 重新分配 `cNvPr@id`；保持原 z-order；最后统一提交。

**理由：** `AddSlide` 已有“空 spTree”的 Stable 契约，直接改默认会破坏依赖空页的调用方；显式入口可先交付，后续大版本再评估默认切换。
**备选：** 直接改 `AddSlide` 行为。会命中现有测试与调用方，不采用。

### 3. 幻灯片尺寸只在创建期设置

新增 `Presentation.SlideSize()` 与 `New(WithSlideSize(...))`。写入 `p:sldSz`；标准比例可写 `type`，非标准比例写 `custom`；范围为 914400–51206400 EMU。已有页面后拒绝改尺寸。

**理由：** 事后修改尺寸会影响所有已有页面、母版和图片几何，超出 v2.2 风险预算；创建期设置可覆盖 pdf2pptx 的批量新建场景。
**备选：** 允许任意时点 `SetSlideSize`。会引入跨页几何重算，不采用。

### 4. Batch 只负责 slide-local 形状，媒体在后续批次接入

`Slide.NewBatch()` 支持 `AddTextBox`、`AddAutoShape`、`AddTable`，提交时一次性 `ApplyPatches` 并一次 `commit`。Batch 内部维护待追加片段与预分配 ID，失败丢弃整个 Batch。`AddPicture` 涉及媒体 Part/关系/哈希去重，留在 v2.3 的媒体批次扩展，不阻塞首批性能收益。

**理由：** slide-local 形状共享同一 slide XML 写入路径，最容易复用既有 `AppendChild`/`ApplyPatches`；图片批处理需要跨 Part 事务，单独设计更安全。
**备选：** 一次 Batch 支持所有 Add*。范围过大，先不做。

### 5. 创建侧文本复用现有 DTO，不另建模型

`TextBoxSpec` 追加 body 属性；`ParagraphSpec` 追加 `ParagraphProps` 字段与 `Runs []RunSpec`；内部继续调用 `textpkg.BuildRPrFragment` 与既有 `BodyProps`/`ParagraphProps` 读写实现。新增字段全部可选，零值为“不写”。

**理由：** 避免读侧与写侧类型漂移；`BodyProps`/`ParagraphProps` 已在公共面暴露，复用它让读回与创建对称。
**备选：** 引入全新的 `TextBoxStyle` 树。会形成两套 DTO，不采用。

### 6. capability manifest 只追加特性项，不升 schema

在现有 `capability.go` Features 中追加/更新 `slide.placeholders`、`slide.size`、`bulk.shape`、`text.authoring` 四项，状态按实际支持范围标记 Supported/Partial。`CapabilityManifestSchemaVersion` 保持 `go-pptx.capability/1.0`；schema v2 留给 `CAP-02`。

**理由：** 本次只是追加能力，不改变 JSON 结构；升 schema 会放大兼容验证范围。

## Risks / Trade-offs

- 占位符克隆引入重复 `cNvPr@id` → 统一走 `allocShapeID()`，并补 `DRAWING_ID_DUPLICATE` 回归测试。
- 标准版式在 PowerPoint/WPS/LibreOffice 的占位符显示差异 → 每类版式至少一组三客户端金样，差异记入客户端差异清单。
- Batch 为性能合并事务，可能弱化逐对象错误定位 → 错误带 Batch 索引与形状规格，失败后文档不变；每项校验在加入 Batch 时完成。
- 创建期尺寸范围与客户端默认值不一致 → 用 16:9、4:3、A4 横竖与自定义尺寸金样；越界显式报错。
- `ParagraphSpec` 增加字段可能让零值语义模糊 → 所有新增字段使用指针/Optional 或 `AnySet` 语义，零值不写 XML。
- 本次只覆盖 slide-local batch；图片批量仍走逐对象路径 → 在文档与 capability Limits 中明确，v2.3 扩展。

## Migration Plan

- 纯追加式变更：现有 `AddSlide`、`AddTextBox`、`AddAutoShape`、`AddTable` 行为与签名不变。
- 新增标准版式只影响 `New()` 默认模板的版式数量；现有以 `Layouts()[0]` 取 Blank 的调用方仍可用，文档声明顺序稳定。
- API 冻结金样按 ADR-015 流程更新计数；`docs/api-reference.md` 重新生成；README 中英文同步。
- 回滚策略：删除新增 API 与标准版式 Part，保留 `AddSlide` 原路径即可；无数据迁移。

## Open Questions

- 标准版式的英文名是否作为长期公共契约，还是仅用于默认模板、允许后续本地化？当前按稳定英文名冻结。
- `AddSlideWithPlaceholders` 是否在 v3 改为 `AddSlide` 默认行为？本次不变，留待兼容性评审。
- Batch 是否需要在 v2.3 接入 `AddPicture` 与 `AddChart`？按媒体/图表实际消费者决定。
- 创建期文本格式的字段命名是否与既有 `ParagraphProps` 完全同名？设计倾向完全同名，若冲突在实现前定稿。
