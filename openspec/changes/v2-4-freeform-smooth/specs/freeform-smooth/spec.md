## ADDED Requirements

### Requirement: Freeform can be smoothed
`FreeformSpec.Smooth` SHALL 为 true 时把点序列写成 cubicBezTo（Catmull-Rom），开放/闭合均可；闭合形状最后回到起点。几何仍为 `GeometryCustom`，包围盒不变。

#### Scenario: Smooth open freeform
- **WHEN** 三点 Smooth=true, Close=false
- **THEN** 命令为 moveTo + 两个 cubicBezTo
- **AND** Geometry 读回 custom

#### Scenario: Smooth closed freeform
- **WHEN** 三点 Smooth=true, Close=true
- **THEN** 命令包含回到起点的 cubicBezTo 与 close
- **AND** 形状可保存/重开
