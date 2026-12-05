## ADDED Requirements

### Requirement: Page-coordinate freeform can be created
库 SHALL 提供 `Slide.AddFreeform(FreeformSpec)`，接收页面 EMU 点序列，计算包围盒、平移坐标，写 moveTo/lnTo/可选 close。少于 2 点或零宽高 SHALL 返回 `ErrInvalidArgument` 且零残留；曲线/圆弧由 `AddCustomShape` 提供。

#### Scenario: Freeform triangle round-trips
- **WHEN** 传入三个页面坐标点并 Close
- **THEN** 形状 Geometry 为 custom，包含 moveTo/lnTo/close
- **AND** 形状 Bounds 与点集包围盒一致

#### Scenario: Degenerate freeform rejected
- **WHEN** 只传 1 点或所有点共线
- **THEN** 返回 `ErrInvalidArgument`
- **AND** spTree 与 revision 不变
