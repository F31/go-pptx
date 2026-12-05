## ADDED Requirements

### Requirement: Custom geometry shapes can be created
库 SHALL 提供 `AddCustomShape`，用 `GeomPath`/`PathCommand` 写 `a:custGeom/a:pathLst`，支持 moveTo/lnTo/cubicBezTo/quadBezTo/close。形状 SHALL 具有有效 `a:xfrm`、`p:cNvPr` 与 `p:spPr`；失败 SHALL NOT 追加形状或改变 revision。

#### Scenario: Custom path round-trips
- **WHEN** 创建含 moveTo/lnTo/cubicBezTo/close 的自定义形状
- **THEN** XML 出现 `a:custGeom` 与对应命令元素
- **AND** `Geometry()` 读回 `GeometryCustom` 与相同命令数

### Requirement: Invalid custom geometry is rejected
库 SHALL 拒绝空路径、未知命令、点数不匹配、负坐标越界、路径数或命令数超预算。`arcTo` 等未支持命令 SHALL 返回 `ErrUnsupportedEdit`。

#### Scenario: Bad path is rejected without residue
- **WHEN** 创建 `cubicBezTo` 只有 2 个点
- **THEN** 返回 `ErrInvalidArgument`
- **AND** spTree 子元素数与 revision 不变
