# go-pptx v2.0.3 Release Notes

> 2026-09-29 · 随 `git tag -s v2.0.3`（SSH 签名）发布
>
> **表格创建侧（TABLE-03）：新增 `Slide.AddTable` 与 `TableSpec`，补齐"能读表格、也能建表格"的
> 对称能力。纯追加式变更，公共 API 无移除、无改名。**

## Table of Contents

- [版本定位](#版本定位)
- [迁移指南 v2.0.2 → v2.0.3](#迁移指南-v202--v203)
- [关键不变量 v2.0.2 → v2.0.3](#关键不变量-v202--v203)
- [Added](#added)
- [Verification](#verification)
- [Compatibility](#compatibility)
- [Known Limitations](#known-limitations)
- [Feedback](#feedback)

## 版本定位

v2.0 之前表格只有读侧（`TableShape.RowCount/ColumnCount/Cell/StyleFlags`），没有创建入口。
调用方若要在页面上新增表格（生成报告、合成语料、模板填充），只能手拼 OOXML——错误率高且绕过
句柄体系。本版补齐写侧，与图表（`AddChart`）一致：

```go
tb, err := slide.AddTable(ctx, pptx.TableSpec{
    X: 914400, Y: 914400, Width: 4000000, Height: 2000000,
    FirstRow: true, BandRow: true,
    Rows: [][]string{
        {"型号", "容量", "价格"},
        {"A100", "80GB", "10000"},
        {"H800", "128GB", "15000"},
    },
})
rows, _ := tb.RowCount()   // 返回句柄即可继续编辑
```

表格与图表/图片的关键差异：**`a:tbl` 图形数据内嵌在 slide XML**（`a:graphicData uri="…/table"`），
不创建外部 Part、不新增 package 关系，因此只走单 Part 补丁（`ApplyPatches`），复杂度远低于
`AddChart` 的关系流编排。

## 迁移指南 v2.0.2 → v2.0.3

**无需改动即可升级**（纯追加式，无签名变更）：

1. 新增 `TableSpec` 与 `Slide.AddTable`，既有 API 全部保留。
2. `AddTable` 返回的 `*TableShape` 与读侧同一套句柄：可直接调用 `RowCount/ColumnCount/Cell/
   StyleFlags/StyleID` 继续编辑。
3. 单元格文本中 `'\n'` 按段落拆分（与 `TextBoxSpec.Text` 语义一致）；`ColWidths/RowHeights`
   缺省时按列数/行数均分表格尺寸。

## 关键不变量 v2.0.2 → v2.0.3

| 项 | v2.0.2 | **v2.0.3** | 结论 |
|---|---:|---:|---|
| 公共 API type 总数 | 166 | **167** | +1（`TableSpec`） |
| `// Stable:` 段落数 | 42 | **42** | 不变 |
| Stable 方法数 | 134 | **135** | +1（`Slide.AddTable`） |
| `// Experimental:` 段落数 | 0 | **0** | 不变 |
| 错误哨兵数 | 17 | **17** | 不变 |

> 按 ADR-015「API 稳定性分级」流程：新增公开 type/方法属有意的追加式演化，已同步
> `pptx/api_surface_test.go` 的 golden 清单并在 PR 说明给出理由（只增不改，binary-compat）。

## Added

- **`pptx.TableSpec`**（Stable）：`X/Y/Width/Height`（EMU）、`Name`、`Rows`（行主序单元格文本矩阵，
  非空、每行等宽）、`ColWidths`/`RowHeights`（长度须等于列/行数；为空均分）、
  `FirstRow`/`BandRow`（写 `a:tblPr`，对应读侧 `TableShape.StyleFlags`）。
- **`Slide.AddTable(ctx context.Context, spec TableSpec) (*TableShape, error)`**（Stable）：
  - 页面追加表格，z-order 最上层；
  - 非法规格拒绝：`Width/Height <= 0`、无行/无列、参差行、`ColWidths`/`RowHeights` 长度不匹配 →
    `ErrInvalidArgument`；
  - 返回句柄经 `tableHandleByID` 按 `cNvPr@id` 定位，与既有 STALE-GUARD 句柄语义一致。
- 回归测试：`pptx/table_create_test.go`
  - `TestAddTable_RoundTrip`：创建 → 读回（行列/单元格/样式）→ `Write` → `OpenReader` 重开，
    全部一致（含 `a:tbl` 内嵌往返）；
  - `TestAddTable_MultiLineCells`：单元格 `'\n'` 拆分段落；
  - `TestAddTable_ValidationErrors`：六类非法参数全部 `ErrInvalidArgument`；
  - `TestAddTable_ZOrderAndShapes`：新表格出现在 `Shapes()` 末尾。
  - ppts 集成：`internal/project/reader_structured_test.go`（`TestGoPPTXReaderExtractsTableCells`）
    用 `AddTable` 生成表格 → `reader.Inspect` 读回 `TableRows/TableCols/TableCells`。

## Verification

- `go test ./...`（pptx + render + internal + scripts 全绿，含 API 冻结护栏
  `TestAPIFrozen*`）。
- `go vet ./...` 通过。
- 跨项目往返：ppts `go build ./...` 通过，`reader_structured_test` 用本版 `AddTable`
  生成 → 读回 `TableCells` 一致。

## Compatibility

- **公共 API**：无移除、无改名、无语义变化；`TableSpec` / `Slide.AddTable` 为纯新增。
- **文件格式**：`a:tbl` 为 OOXML 标准表格元素；未引用 `tableStyles.xml` 样式 ID
  （PowerPoint 使用默认表格样式），读侧 `StyleID()` 返回空串——与既有行为一致。
- **冻结清单**：`pptx/api_surface_test.go` golden 已按 ADR-015 同步。

## Known Limitations

- 暂不提供 `Merge/Unmerge`、单元格样式（`a:tcPr` 内容）的**创建期**参数——创建后可经
  既有 `TableShape.Merge` / `Cell.TextFrame` 继续编辑。
- 未写 `tableStyleId`（`a:tblPr`），创建出的表格使用宿主 PowerPoint 的默认表格外观。

## Feedback

问题/建议提交到 `github.com/F31/go-pptx/issues`。
