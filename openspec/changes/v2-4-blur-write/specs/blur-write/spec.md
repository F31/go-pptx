## ADDED Requirements

### Requirement: Blur write
`SetBlur` SHALL 写 `a:effectLst/a:blur`。

#### Scenario: Blur readback
- **WHEN** SetBlur is called with radius/grow
- **THEN** Effects() reports an EffectBlur with matching radius and grow
