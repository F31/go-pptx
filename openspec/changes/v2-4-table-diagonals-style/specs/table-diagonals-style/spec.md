## ADDED Requirements

### Requirement: Table diagonal borders
`CellBordersSpec` SHALL 支持 `TlToBr`/`BlToTr`，写 `a:lnTlToBr`/`a:lnBlToTr`。

#### Scenario: Two diagonals
- **WHEN** both diagonal borders are set
- **THEN** XML contains `a:lnTlToBr` and `a:lnBlToTr`

### Requirement: Table style ID
`TableSpec.StyleID` SHALL 写 `a:tblPr/a:tableStyleId`；非法 GUID 返回 `ErrInvalidArgument`。

#### Scenario: Built-in style
- **WHEN** StyleID is `{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}`
- **THEN** XML contains that `a:tableStyleId` child
