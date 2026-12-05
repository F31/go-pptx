## ADDED Requirements

### Requirement: Actual read budget
OPC Part readers SHALL 在 Index 生命周期内累计实际解压读取量，超过 MaxTotalBytes 返回 ErrLimitExceeded。

#### Scenario: Repeated reads exceed total
- **WHEN** multiple Part reads cumulatively exceed MaxTotalBytes
- **THEN** the read returns an error wrapping ErrLimitExceeded
