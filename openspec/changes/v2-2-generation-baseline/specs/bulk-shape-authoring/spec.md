## ADDED Requirements

### Requirement: Batch creates multiple shapes in one transaction
库 SHALL 提供 `Slide.NewBatch()` 与 `Batch.AddTextBox`、`Batch.AddAutoShape`、`Batch.AddTable`，按调用顺序追加形状并保持 z-order。`Batch.Commit()` SHALL 在一次事务中提交全部形状；任一输入非法时 SHALL 返回错误且文档状态、revision 与既有形状保持不变。批内形状 SHALL 使用唯一且单调递增的 `cNvPr@id`。

#### Scenario: Multiple shapes are appended in call order
- **WHEN** 在同一批次中依次添加文本框、自选图形和表格并提交
- **THEN** `Slides()[0].Shapes()` 返回的形状顺序与调用顺序一致
- **AND** 每个形状可正常读写文本、几何与表格内容

#### Scenario: Invalid batch item leaves zero residue
- **WHEN** 批次中第二个形状的宽度为 0 并触发校验失败
- **THEN** `Commit()` 返回 `ErrInvalidArgument`
- **AND** 文档 revision 不递增，页面中不出现第一个形状，保存输出与提交前一致

#### Scenario: Batch shape IDs do not collide
- **WHEN** 已存在形状后提交包含多个新形状的批次
- **THEN** 每个新形状的 `cNvPr@id` 在文档内唯一
- **AND** 单页 1000 个形状的批次不会产生重复 ID

### Requirement: Batch authoring scales without per-object transaction overhead
`Batch.Commit()` SHALL 在一次提交中完成 slide Part 的解析与补丁，不得为每个对象递增 revision 或重复解析整页 XML。批量构建 SHALL 在对象数量增长时保持近线性耗时；1k 与 5k 对象的微基准结果 SHALL 作为回归证据保存。

#### Scenario: First batch commit bumps revision once
- **WHEN** 向同一批次添加 1000 个文本框并调用一次 `Commit()`
- **THEN** `Presentation.Revision()` 相对提交前只递增一次
- **AND** 页面包含 1000 个可枚举的形状

#### Scenario: Large batch benchmark shows linear growth
- **WHEN** 运行 `BenchmarkBatchAddTextBox/1000` 与 `/5000`
- **THEN** 每对象耗时不存在数量级恶化
- **AND** 基准报告记录在性能门禁中
