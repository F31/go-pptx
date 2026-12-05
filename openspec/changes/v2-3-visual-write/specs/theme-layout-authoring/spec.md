## ADDED Requirements

### Requirement: Theme fonts and colors can be written
库 SHALL 提供 `Presentation.Theme().SetFonts`（Major/Minor 的 Latin/EA/CS）与 `SetColors`（12 色方案）。写入 SHALL 只修改 `a:majorFont`/`a:minorFont` 与 `a:clrScheme` 子集，SHALL 保留 `a:fmtScheme` 与未知扩展元素。颜色 SHALL 支持 scheme/sRGB，字体名 SHALL 非空且受长度限制。

#### Scenario: Theme font and color changes propagate
- **WHEN** 修改 Major/Minor 字体与 12 色方案后重新打开
- **THEN** 引用主题字体的文本使用新字体，显式字体文本保持不变
- **AND** 主题中的 `a:fmtScheme` 与未知元素仍然存在

#### Scenario: Invalid theme input is rejected
- **WHEN** 字体名为空或颜色方案项缺失
- **THEN** 返回 `ErrInvalidArgument`
- **AND** 主题 Part 与 revision 保持不变

### Requirement: Layouts can be created on an existing master
库 SHALL 提供 `Presentation.Master(index)` 返回 `MasterRef`，并允许 `MasterRef.AddLayout(LayoutSpec)` 创建 `p:sldLayout`。创建 SHALL 写入稳定名称、可选占位符（title/body/obj/subTitle/dt/ftr/sldNum）与 `p:ph type/idx`、可选背景/形状、master 关系、`p:sldLayoutIdLst` 唯一 ID 与 Content Types。跨文档/无效 master SHALL 显式失败。

#### Scenario: New layout is usable by AddSlide
- **WHEN** 在现有 master 上创建带 title/body 占位符的新版式
- **THEN** `Presentation.Layouts()` 返回该版式
- **AND** `AddSlideWithPlaceholders` 能克隆其占位符并保存

#### Scenario: Layout ID collision is rejected
- **WHEN** LayoutSpec 请求的 layout ID 已存在
- **THEN** 返回 `ErrValidationFailed`
- **AND** 不写入重复的 `p:sldLayoutId`

### Requirement: Unused layouts can be removed safely
库 SHALL 提供 `Presentation.RemoveUnusedLayouts()`，仅删除未被子关系/页面引用的版式，并同步更新 master 的 `p:sldLayoutIdLst`、关系流与 Content Types。被引用或来源不明的版式 SHALL 保留；部分失败 SHALL 保持原文档不变。

#### Scenario: Unused layout is removed
- **WHEN** 创建临时版式后没有页面使用它
- **THEN** `RemoveUnusedLayouts` 删除版式 Part、关系与 Content Type Override
- **AND** 既有标准版式与页面不受影响

#### Scenario: Referenced layout is kept
- **WHEN** 版式仍被至少一页使用
- **THEN** 该版式不被删除
- **AND** 页面关系与显示保持有效
