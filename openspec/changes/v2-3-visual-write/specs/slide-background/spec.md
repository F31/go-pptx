## ADDED Requirements

### Requirement: Slide, layout, and master backgrounds can be set or inherited
库 SHALL 提供 `Slide.SetBackground`、`LayoutRef.SetBackground`、`MasterRef.SetBackground`，支持 solid、linear/path gradient 与 follow-master 模式。背景 SHALL 写入 `p:cSld/p:bg`（`p:bgPr` 或 `p:bgRef`），并与 `FillSpec` 共享颜色/色标校验。未设置本地背景时 SHALL 保持继承；读取 SHALL 区分本地背景与继承背景。

#### Scenario: Slide solid background is written and inherited
- **WHEN** 对页面设置纯色背景，另一页面不设置
- **THEN** 第一页出现本地 `p:bgPr`
- **AND** 第二页不写本地背景并继续继承版式/母版背景

#### Scenario: Layout and master backgrounds propagate
- **WHEN** 给版式设定背景并新建使用该版式的页面
- **THEN** 新页在未设置本地背景时显示版式背景
- **AND** 给母版设定背景时，未设置本地背景的版式与页面继续继承

### Requirement: Image backgrounds reuse media safety and purpose budgets
图片背景 SHALL 复用媒体哈希去重、格式探测与既有媒体预算；SHALL 支持 stretch/tile 子集。背景图片 SHALL 作为独立 media Part 关系写入，不隐式重采样；SVG 背景沿用 SVG 安全规则。透明/渐变背景 SHALL 复用 `FillSpec`，图案填充与效果 SHALL 显式拒绝。

#### Scenario: Image background is deduplicated
- **WHEN** 同一图片用于页面背景和图片形状
- **THEN** 包内复用同一媒体 Part 或按既有去重策略复用
- **AND** 背景关系指向该媒体 Part

#### Scenario: Oversized or unsafe image background is rejected
- **WHEN** 背景图片超过媒体预算或 SVG 含脚本/外部引用
- **THEN** 返回 `ErrLimitExceeded` 或 `ErrValidationFailed`
- **AND** 文档状态保持不变
