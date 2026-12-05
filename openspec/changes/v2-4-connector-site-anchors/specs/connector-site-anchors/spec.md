## ADDED Requirements

### Requirement: Connector site anchors
`ConnectorSpec.UseSites` SHALL 在 AutoRoute 时按 StartSite/EndSite 锚定 rect/roundRect/ellipse。

#### Scenario: Rect top sites
- **WHEN** both rect shapes are horizontally aligned and sites are 0
- **THEN** connector xfrm starts at each shape's top-center

#### Scenario: Reroute keeps sites
- **WHEN** a site-anchored shape moves
- **THEN** SetShapePosition recomputes with the same site anchors
