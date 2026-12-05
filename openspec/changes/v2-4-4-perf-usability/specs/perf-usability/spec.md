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


### Requirement: Chart conversion helpers
`ChartDataFromSpec` / `ChartSpecFromData` SHALL 互转图表数据模型并复制切片。

#### Scenario: Round trip
- **WHEN** a ChartSpec is converted to ChartData and back
- **THEN** data fields are preserved

### Requirement: Batch table styles
`TableShape.EffectiveCellStyles` SHALL 返回整表样式矩阵，并复用样式库/环境/网格。

#### Scenario: Batch matches per-cell
- **WHEN** a table has multiple cells
- **THEN** batch styles match Cell.EffectiveCellStyle


### Requirement: Save write stats
`SaveReport` SHALL expose raw/streamed/patched/new Part counts after save/write.

#### Scenario: Raw media save
- **WHEN** an unchanged media Part is saved
- **THEN** SaveReport.RawParts is greater than zero
