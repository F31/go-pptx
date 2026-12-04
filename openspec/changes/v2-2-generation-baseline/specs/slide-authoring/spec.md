## ADDED Requirements

### Requirement: Default presentation provides standard layouts
`pptx.New()` 的内置模板 SHALL 至少提供 Blank、Title Slide、Title and Content、Two Content 四个标准版式。每个版式 SHALL 具有稳定的英文名称，并在 spTree 中携带可识别的 `p:ph` 占位符元数据；`p:sldMasterIdLst`、`p:sldLayoutIdLst`、关系流与 Content Types SHALL 相互一致。

#### Scenario: New presentation exposes standard layouts
- **WHEN** 调用 `pptx.New()` 后读取 `Presentation.Layouts()`
- **THEN** 至少返回四个标准版式，名称分别为 `Blank`、`Title Slide`、`Title and Content`、`Two Content`
- **AND** 每个版式都能被 `Presentation.AddSlide` 正常使用

#### Scenario: Layout placeholder metadata is discoverable
- **WHEN** 读取 `Title and Content` 版式的占位符
- **THEN** 至少可识别一个 title 占位符和一个 body/object 占位符
- **AND** 占位符类型、索引与 z-order 在多次打开同一文件时保持一致

### Requirement: New slides can clone layout placeholders
库 SHALL 提供显式的占位符克隆入口（如 `AddSlideWithPlaceholders`），用于把版式中可克隆的占位符复制到新页。克隆 SHALL 跳过 date、footer、slide number 等 latent 占位符，保持版式中的 z-order，为每个克隆形状分配新的 `cNvPr@id`，且克隆形状默认不携带正文内容。现有 `AddSlide` 的空白页行为 SHALL 保持不变。

#### Scenario: Title and body placeholders are editable on a new slide
- **WHEN** 用户基于 `Title and Content` 创建带占位符的新页
- **THEN** 新页包含可定位的 title 与 body 占位符
- **AND** 用户可通过 `TextFrame` 写入标题与正文，保存后重新打开仍可读回

#### Scenario: Latent placeholders are not cloned
- **WHEN** 版式包含 date、footer 或 slide number 占位符
- **THEN** 带占位符克隆创建的新页不包含这些 latent 占位符
- **AND** 页面其余可克隆占位符的数量与顺序不受影响

#### Scenario: Cloned placeholders do not collide with existing shape IDs
- **WHEN** 同一文档中已存在形状后创建带占位符的新页
- **THEN** 克隆占位符的 `cNvPr@id` 与文档内既有 ID 唯一
- **AND** 删除旧形状后不会复用已释放的 ID
