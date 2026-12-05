## ADDED Requirements

### Requirement: Inner shadow write
`SetInnerShadow` SHALL 写 `a:effectLst/a:innerShdw`。

#### Scenario: Inner shadow readback
- **WHEN** SetInnerShadow is called
- **THEN** Effects() reports an inner shadow with matching fields

### Requirement: Fill overlay write
`SetFillOverlay` SHALL 写 `a:fillOverlay`，颜色包在 `a:solidFill` 内。

#### Scenario: Fill overlay readback
- **WHEN** SetFillOverlay is called with color/blend/alpha
- **THEN** Effects() reports a fill overlay with matching color/blend
