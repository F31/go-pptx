# ADR-035: v2.2 生成基线（标准版式、占位符克隆、尺寸、Batch 与富文本创建）

- 状态：Accepted
- 日期：2026-12-04
- 关联：V2.7-patch `SLIDE-01/02`、`BULK-01`、`TEXT-04a`；ADR-015、ADR-030、ADR-031

## Context

v2.1.0 的生成路径缺三块：`New()` 只有一个 Blank 版式，`AddSlide` 只建空 spTree，
新页无法直接编辑 title/body 占位符；没有公开幻灯片尺寸 API；逐对象 Add* 每个形状
独立提交事务并清空解析缓存，批量创建接近 O(n²)。python-pptx 在这些入口上提供了
`add_slide(layout)` 克隆占位符、`slide_width/slide_height` 与批量构建体验。

## Decision

1. **默认模板内置四个标准版式**：Blank、Title Slide、Title and Content、Two Content；
   名称为稳定英文契约，占位符带 `p:ph type/idx`，Part/关系/Content Types 由库统一维护。
2. **占位符克隆是显式入口**：新增 `Presentation.AddSlideWithPlaceholders`；排除
   date/footer/slideNum；保持 z-order；清空正文；使用 `allocShapeID()` 分配新 ID。
   `AddSlide` 的空页行为不变。
3. **尺寸仅在创建期设置**：新增 `SlideSize()` 与 `New(WithSlideSize(...))`；范围
   914400–51206400 EMU；非标准比例写 `type="custom"`；已有页面时拒绝变更。
4. **Batch 首批只做 slide-local 形状**：`Slide.NewBatch()` 支持 TextBox/AutoShape/Table，
   Commit 一次 `ApplyPatches` + 一次 revision；Picture/Chart 留给媒体/图表批次。
5. **创建侧富文本复用现有 DTO**：`TextBoxSpec.Body` 扩展 `BodyProps`；
   `ParagraphSpec` 复用 `Spacing/Bullet/FontStyle`，不新建第二套文本模型。
6. **capability schema 不升版**：只追加 Features 项，schema 仍为
   `go-pptx.capability/1.0`；`CAP-02` 的 generation 段留给后续变更。

## Consequences

- 现有 `AddSlide` / `Add*` 默认行为不变，变更保持追加式。
- 标准版式与占位符克隆需要三客户端金样，尤其是 WPS 对占位符继承的差异。
- Batch 失败后 ID 已被消耗但不回退；文档状态不变，ID 不复用符合 STALE-GUARD 语义。
- 非标准命名空间前缀的用户模板可能无法克隆占位符，`AppendChild` 会显式拒绝。
