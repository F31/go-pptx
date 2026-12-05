## ADDED Requirements

### Requirement: Freeform least squares
`FreeformSpec.LeastSquares` SHALL 对打开点序列做分段三次贝塞尔最小二乘拟合；`Close` 同时使用 SHALL 返回 ErrInvalidArgument。

#### Scenario: Fit sampled curve
- **WHEN** 4+ points are sampled from a smooth curve and LeastSquares=true
- **THEN** path contains cubicBezTo segments
- **AND** fitted curve stays near the input points
