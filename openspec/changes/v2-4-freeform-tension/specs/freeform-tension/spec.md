## ADDED Requirements

### Requirement: Freeform smoothing tension is configurable
`FreeformSpec.Tension` SHALL 在 [0,1] 控制 Catmull-Rom 强度：0 标准、1 接近直线。非法值 SHALL 返回 `ErrInvalidArgument` 且不修改文档。`Smooth=false` 时忽略。

#### Scenario: Tension controls smoothing
- **WHEN** Smooth=true, Tension=1
- **THEN** cubicBezTo 控制点贴近端点
- **AND** Geometry 仍为 custom

#### Scenario: Invalid tension rejected
- **WHEN** Tension=-1/2/NaN
- **THEN** 返回 `ErrInvalidArgument` 且 revision 不变
