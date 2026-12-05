## ADDED Requirements

### Requirement: arcTo and guides can be written
`PathCommand` SHALL 支持 `arcTo` 的 `WR/HR/StartAngle/SwingAngle`；`CustomShapeSpec.Guides` SHALL 写 `a:gdLst`。读回 SHALL 保留同样属性与 guide 名称/公式。缺少点、非正半径、空/重复 guide 名称、超预算 SHALL 返回显式错误且零残留。

#### Scenario: Arc and guide round-trip
- **WHEN** 创建含 arcTo 与一个 guide 的自定义形状
- **THEN** XML 出现 `a:arcTo wR/hR/stAng/swAng` 与 `a:gd`
- **AND** `Geometry()` 回读相同 guide/arc 字段

#### Scenario: Invalid arc rejected
- **WHEN** arcTo 半径为 0 或点数不为 1
- **THEN** 返回 `ErrInvalidArgument`
- **AND** revision 不变
