## ADDED Requirements

### Requirement: Existing top-level shapes can be grouped
库 SHALL 提供 `Slide.AddGroup(GroupSpec)`，按形状 ID 组合顶层形状，生成 `p:grpSp`，保留子元素字节与 z-order，并返回 `*GroupShape`。组 `a:xfrm` SHALL 使用 `chOff/chExt = off/ext`，使子坐标不变。重复/不存在 ID、无形状、零尺寸包围盒 SHALL 返回显式错误且不修改文档。

#### Scenario: Two shapes group and round-trip
- **WHEN** 对两个 AutoShape 调用 `AddGroup`
- **THEN** spTree 出现一个 `p:grpSp`，`Children()` 按原 z-order 返回两个子形状
- **AND** 子形状 ID 与包围盒语义保持不变

#### Scenario: Bad group request leaves no residue
- **WHEN** ID 重复或不存在
- **THEN** 返回 `ErrInvalidArgument` 或 `ErrNotFound`
- **AND** spTree 与 revision 不变

### Requirement: Groups can be ungrouped
`GroupShape.Ungroup` SHALL 把组内子形状原始字节按 z-order 还原到组所在位置，并删除组元素。组句柄在成功后失效。

#### Scenario: Ungroup restores top-level shapes
- **WHEN** 对已组合的两个形状调用 `Ungroup`
- **THEN** 顶层形状数恢复，子形状 ID 不变
- **AND** 组元素消失
