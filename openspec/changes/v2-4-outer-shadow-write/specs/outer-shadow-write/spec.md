## ADDED Requirements

### Requirement: Outer shadow write
`SetShadow` SHALL 写 `p:spPr/a:effectLst/a:outerShdw`，并保留 effectLst 内其它效果。

#### Scenario: Write shadow
- **WHEN** SetShadow is called with blur/distance/color/alpha
- **THEN** XML contains a matching outerShdw
- **AND** Effects() reports an outer shadow

#### Scenario: Clear shadow
- **WHEN** ClearShadow is called
- **THEN** only outerShdw is removed
