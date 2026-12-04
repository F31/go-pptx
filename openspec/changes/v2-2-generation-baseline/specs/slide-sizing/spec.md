## ADDED Requirements

### Requirement: Presentation slide size can be read and configured at creation
库 SHALL 提供 `Presentation.SlideSize()` 读取当前幻灯片尺寸（EMU），并 SHALL 允许在 `pptx.New()` 时通过选项写入自定义 `p:sldSz`。尺寸 SHALL 落在 914400–51206400 EMU（1–56 英寸）范围内；非标准比例 SHALL 写为 `type="custom"`。默认尺寸 SHALL 保持现有 12192000×6858000（16:9）。文档已有页面后修改尺寸 SHALL 返回显式错误。

#### Scenario: Default slide size is unchanged
- **WHEN** 调用 `pptx.New()` 且未指定尺寸
- **THEN** `SlideSize()` 返回 12192000×6858000 EMU
- **AND** `p:sldSz` 不出现非空自定义类型

#### Scenario: Custom size is written and readable
- **WHEN** 使用 A4 横向尺寸创建演示文稿
- **THEN** 保存后的 `p:sldSz@cx` / `p:sldSz@cy` 与输入一致
- **AND** 重新打开后 `SlideSize()` 返回相同值

#### Scenario: Invalid size is rejected
- **WHEN** 创建时传入小于 914400 或大于 51206400 的尺寸
- **THEN** `New` 返回可判定的范围错误
- **AND** 不产生可保存的文档状态

#### Scenario: Resizing after slides exist is rejected
- **WHEN** 文档已包含至少一页后请求修改幻灯片尺寸
- **THEN** 操作返回 `ErrUnsupportedEdit` 或等价的显式错误
- **AND** 文档中的页面与尺寸保持不变
