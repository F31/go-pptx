## ADDED Requirements

### Requirement: Raw data descriptor
未变 media Part 在存在 data descriptor 时 SHALL 仍可走 raw 直通，且复制字节数必须与中央目录声明一致。

#### Scenario: Raw descriptor media
- **WHEN** an unchanged media Part was written with a data descriptor
- **THEN** SavePlan keeps its compressed frame and copies the declared byte count

### Requirement: PartBytesErr
`PartBytesErr` SHALL 返回原始字节或可分类错误；`PartBytes` SHALL 保持 bool 兼容。

#### Scenario: Missing part
- **WHEN** PartBytesErr is called for a missing Part
- **THEN** error wraps ErrNotFound
