## ADDED Requirements

### Requirement: Freeform points can be simplified
`FreeformSpec.SimplifyTolerance` SHALL 在 >0 时用 RDP 简化点序列，保留首末点；简化后至少 2 点。负容差 SHALL 返回 `ErrInvalidArgument` 且零残留。包围盒仍按原始点计算。

#### Scenario: Dense zigzag is simplified
- **WHEN** 传入密集带小抖动点并设置容差
- **THEN** 生成路径命令数少于原始点数
- **AND** 首末点保持不变

#### Scenario: Negative tolerance rejected
- **WHEN** SimplifyTolerance < 0
- **THEN** 返回 ErrInvalidArgument 且 revision 不变
