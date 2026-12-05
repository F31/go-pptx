## ADDED Requirements

### Requirement: Evaluate geom guide formula
`EvalGeomFormula` SHALL 求值受支持的 DrawingML guide 前缀公式。

#### Scenario: Evaluate val
- **WHEN** fmla is "val 25000"
- **THEN** result is 25000

#### Scenario: Reject unknown command
- **WHEN** fmla uses an unknown command
- **THEN** error wraps ErrInvalidArgument
