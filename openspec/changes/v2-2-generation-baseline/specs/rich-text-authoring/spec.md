## ADDED Requirements

### Requirement: Text box creation controls body layout
`TextBoxSpec` SHALL 支持创建期内边距（left/top/right/bottom）、垂直锚点、自动换行、自动适应（none / shrink / shape-to-text）与垂直方向（horz / vert / vert270 / eaVert 等既有子集）。创建路径 SHALL 显式写入对应 `a:bodyPr` 属性，不依赖客户端默认值。非法数值 SHALL 返回可判定的校验错误。

#### Scenario: Body layout properties round-trip
- **WHEN** 创建带 4pt 内边距、垂直居中、关闭自动换行的文本框
- **THEN** `TextFrame.BodyProps()` 读回相同的边距、锚点与换行状态
- **AND** 保存并重新打开后属性保持一致

#### Scenario: Invalid body property is rejected
- **WHEN** 文本框自动适应值不在声明子集内
- **THEN** `AddTextBox` 返回 `ErrInvalidArgument` 或 `ErrUnsupportedEdit`
- **AND** 不生成带未知属性的 XML

### Requirement: Paragraph creation controls paragraph and run formatting
`ParagraphSpec` SHALL 支持对齐、左缩进、首行缩进、行距、段前/段后间距、层级与基础 bullet（none / char / autoNum），并 SHALL 支持一个段落内包含多个 `RunSpec`，每个 Run 可独立携带 `FontStyle`。文本写入 SHALL 过滤 XML 非法控制字符；不支持的项目符号或格式 SHALL 显式报错。

#### Scenario: Formatted paragraph is created and read back
- **WHEN** 追加一个带项目符号、居中对齐、1.5 倍行距且包含两个不同字体 Run 的段落
- **THEN** `ParagraphProps()` 与 `TextRun.ExplicitFont()` 读回对应属性
- **AND** 保存后的文件在客户端中显示段落格式，而不是依赖默认样式

#### Scenario: Unsupported bullet type is rejected
- **WHEN** 请求的 bullet 类型不在声明子集内
- **THEN** `AddParagraph` 返回 `ErrUnsupportedEdit`
- **AND** 原正文段落与排版保持不变
