## ADDED Requirements

### Requirement: Picture transparency can be written and read
库 SHALL 提供 `PictureShape.SetTransparency(percent)` / `Transparency()`，写/读 `p:blipFill/a:blip/a:alphaModFix@amt`。percent 必须在 [0,100]，非有限/越界返回 `ErrInvalidArgument` 且不修改 XML。

#### Scenario: Transparency round-trip
- **WHEN** 设置 40% 透明度
- **THEN** XML 出现 `a:alphaModFix amt="60000"`
- **AND** `Transparency()` 返回 40

#### Scenario: Invalid value rejected
- **WHEN** 设置 NaN 或 101
- **THEN** 返回 `ErrInvalidArgument`
- **AND** 图片 XML 与 revision 不变
