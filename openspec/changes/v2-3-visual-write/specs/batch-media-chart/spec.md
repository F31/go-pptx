## ADDED Requirements

### Requirement: Batch authoring includes Picture and Chart without partial commit
Batch SHALL 新增 `AddPicture` 与 `AddChart`，与 TextBox/AutoShape/Table 共用调用顺序、形状 ID 与 z-order。`Commit` SHALL 在一次事务中写入 slide XML、媒体 Part/关系与 chart workbook；任一 Add/Commit 失败 SHALL 不改变文档、revision 或既有关系。媒体哈希去重、图片 crop 与 chart workbook 校验 SHALL 在提交前完成。

#### Scenario: Pictures and charts commit atomically
- **WHEN** 同一批次添加 TextBox、Picture 和 Chart 后 Commit
- **THEN** 页面形状顺序与调用顺序一致
- **AND** 媒体 Part、关系、chart 与 workbook 均存在且可读回

#### Scenario: Invalid chart media leaves no residue
- **WHEN** 批次中 Picture 超预算或 Chart 数据非法
- **THEN** `Commit` 返回 `ErrLimitExceeded` 或 `ErrValidationFailed`
- **AND** 不产生媒体/chart Part、关系或 shape，revision 不递增
