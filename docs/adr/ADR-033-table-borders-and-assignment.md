# ADR-033: 表格写入与共享边归属（TABLE-02 / TABLE-02a）

- **状态**: Accepted（设计冻结；实现随 TABLE-02 合并交付）
- **日期**: 2026-10-20
- **关联 ADR**: ADR-015（API 稳定性分级）
- **关联设计**: 《go-pptx 能力缺口补丁方案 V2.8-patch》TABLE-02a、V2.7-patch TABLE-02

## 上下文

当前 `Slide.AddTable` 只接受文本矩阵，无法写入边框/填充；读侧 `CellBorders` 是解析结果
类型，不适合作为写侧 DTO。V2.8 又要求提供共享边归属辅助，避免相邻单元格双倍线宽。
TABLE-02a 依赖 TABLE-02，必须合并交付，不能单独验收。

## 决策

### 最小写入面

首版 `TableSpec` 扩展只包含：

- 四向边框：宽度、颜色、`solid/dash`；
- 纯色填充；
- 创建期合并 `RowSpan/ColSpan`；
- 单元格边距与锚点；
- 保留现有 `Rows [][]string` 简写路径，新字段为空时走原路径。

明确不做：对角线 `TlToBr/BlToTr`、表格样式矩阵、主题线引用、复杂填充。对角线随后续
表格增强批次追加。

### 写侧 DTO 与读侧分离

新增写侧 `BorderSpec` / `CellBordersSpec` / `CellSpec`，不复用读侧
`ResolvedValue[CellBorder]`。读侧类型继续服务样式解析，写侧类型只表达“要写什么”。

### 共享边归属

提供纯函数：

```go
type GridBorders struct {
    Rows, Cols int
    // At 返回指定格位的四向边框。
}
func AssignGridBorders(rows, cols int, edges []GridEdge) (GridBorders, error)
```

- 返回矩阵而不是 map：O(1) 查询、无迭代顺序问题、易冻结；
- 归属按**边界索引**定义，并在 GoDoc 与金样中写死，避免 0/1-based 的奇偶歧义；
- 每条几何边必须被恰好一个单元格声明；重复或越界返回 `ErrValidationFailed` 并定位；
- 首版每条几何边只携带一个 `BorderSpec`，避免双写；两侧样式冲突的合并与诊断随
  后续“双样式输入”批次追加，不在首版隐式猜测；
- 输出直接喂给 `CellSpec.Borders`，不引入第二套写路径；
- `GridBorders.ApplyToCells` 把几何归属应用到结构化单元格：合并区只取外边界，
  内部边不写，避免双倍线宽。

## 后果

- TABLE-02a 与 TABLE-02 合并验收，避免依赖倒置；
- 首版范围可控，不因对角线或样式系统膨胀；
- 写侧 DTO 与读侧解析解耦，后续扩展对角线只追加字段；
- 归属矩阵使调用方易于按行列写入，避免 map 迭代带来的非确定性。

## 验收

- 四向边框、粗边框、虚线、部分边框、合并单元格金样三客户端零双倍线宽；
- 每条边恰好声明一次；重叠/越界用例返回 `ErrValidationFailed`；
- 写侧 DTO 往返读回一致；
- 10k 单元格构建与保存基准纳入性能报告。
