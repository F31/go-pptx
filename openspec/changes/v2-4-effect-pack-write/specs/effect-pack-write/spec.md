## ADDED Requirements

### Requirement: Glow write
`SetGlow` SHALL 写 `a:effectLst/a:glow`。

#### Scenario: Glow readback
- **WHEN** SetGlow is called with radius/color/alpha
- **THEN** Effects() reports a glow with matching radius and color

### Requirement: Soft edge write
`SetSoftEdge` SHALL 写 `a:effectLst/a:softEdge`。

#### Scenario: Soft edge readback
- **WHEN** SetSoftEdge is called with a radius
- **THEN** Effects() reports a soft edge with that radius

### Requirement: Reflection write
`SetReflection` SHALL 写 `a:effectLst/a:reflection`。

#### Scenario: Reflection readback
- **WHEN** SetReflection is called with opacity/position/direction
- **THEN** Effects() reports a reflection with matching fields
