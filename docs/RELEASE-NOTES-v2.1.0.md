# go-pptx v2.1.0 Release Notes

> 2026-10-21 · 随 `git tag -s v2.1.0`（SSH 签名）发布
>
> **确定性保存、Pt 坐标输入、表格结构化写入与共享边归属。**
> 纯追加式变更：既有 EMU 路径、`Rows` 表格路径与默认保存行为均不变。

## Table of Contents

- [版本定位](#版本定位)
- [迁移指南 v2.0.3 → v2.1.0](#迁移指南-v203--v210)
- [关键不变量 v2.0.3 → v2.1.0](#关键不变量-v203--v210)
- [Added](#added)
- [Changed / Fixed](#changed--fixed)
- [Verification](#verification)
- [Compatibility](#compatibility)
- [Known Limitations](#known-limitations)
- [Feedback](#feedback)

## 版本定位

v2.1.0 补齐 pdf2pptx 生成链路上的三项底座能力：

1. **输出字节可复现**：显式开启确定性保存，固定 ZIP 时间戳与库代管 `dcterms:modified`；
   raw 直通保留源压缩帧，仅规范化 header 时间。
2. **精确坐标输入**：新增 `PtRect` 与 TextBox/AutoShape/Picture 的 Pt 重载，统一
   `RoundToEven`、先边界后尺寸与半开区间语义；既有 EMU helper 不改。
3. **表格精确写入**：结构化单元格、四向边框/dash、纯色填充、创建期合并、边距/锚点，
   以及按边界索引唯一归属的共享边辅助，避免接缝双倍线宽。

## 迁移指南 v2.0.3 → v2.1.0

**无需改动即可升级**（纯追加式，无签名变更、无默认行为变化）：

1. 确定性保存默认关闭；需要时显式传 `pptx.WithDeterministicSave(...)`。
2. 既有 `EMUFromPoints/EMUFromInches` 仍使用 `math.Round`；新 Pt 输入请使用
   `PtRect.EMU()` / `Add*Pt`。
3. `TableSpec.Rows` 简写路径保持不变；结构化写入使用 `TableSpec.Cells`，两者互斥。
4. `SaveReport` 新增 `Deterministic` 字段；既有字段保留。

## 关键不变量 v2.0.3 → v2.1.0

| 项 | v2.0.3 | **v2.1.0** | 结论 |
|---|---:|---:|---|
| 公共 API type 总数 | 167 | **179** | +12（DETER/UNIT/TABLE） |
| `// Stable:` 段落数 | 42 | **54** | +12 |
| Stable 方法数 | 135 | **141** | +6 |
| `// Experimental:` 段落数 | 0 | **0** | 不变 |
| 错误哨兵数 | 17 | **17** | 不变 |

> 按 ADR-015 流程：新增公开 type/方法均为追加式演化，已同步
> `pptx/api_surface_test.go` 与 `docs/api-reference.md`。

## Added

### 确定性保存（DETER-01a/01c）

- **`pptx.DeterministicSpec`**（Stable）与 **`WithDeterministicSave`**：
  `FixedTime` 固定所有输出条目时间，范围 1980-01-01..2107-12-31。
- **`SaveReport.Deterministic`**：标记本次保存是否启用确定性模式。
- raw 条目固定 DOS 时间并剔除时间类 Extra；保留源 Method 与原始压缩帧。
- 媒体去重、音视频查找、版式来源等 map 早退遍历改为按 PartName 排序；
  `SavePlan.Diagnostics` 按 `(Part, Code, Message)` 稳定排序。

### Pt 坐标输入（UNIT-01 首批）

- **`pptx.PtRect`**（Stable）与 `PtRect.EMU()`：`math.RoundToEven`、先取整边界再算宽高、
  半开区间；NaN/Inf/反向矩形/溢出显式报错。
- **`Slide.AddTextBoxPt` / `AddAutoShapePt` / `AddPicturePt`**（Stable）：
  薄转换后转调既有 EMU 路径；`FitOriginalSize` 只取左上角。
- 首批只铺真实消费者需要的三个入口；Table/Chart/Video/Audio 等按需追加。

### 表格结构化写入（TABLE-02/02a）

- **`TableSpec.Cells` + `CellSpec` / `BorderSpec` / `CellBordersSpec` / `CellFillSpec` / `CellMargins`**
  （Stable）：四向边框（solid/dash）、纯色填充、创建期合并、边距/锚点；
  稀疏单元格自动补空；`Rows` 与 `Cells` 互斥。
- **`AssignGridBorders(rows, cols, edges)` + `GridEdge` / `GridBorders`**（Stable）：
  按边界索引把每条几何边分配给唯一单元格；重复/越界返回 `ErrValidationFailed`。
- **`GridBorders.ApplyToCells`**（Stable）：合并区只取外边界，内部边不写，避免双倍线宽。
- 未实现：对角线 `TlToBr/BlToTr`、表格样式矩阵、主题线引用。

### Capability / 文档

- capability 新增 `save.deterministic`（Supported）、`unit.rounding`（Partial）、
  `table.exact_write`（Partial）；schema 仍为 `go-pptx.capability/1.0`。
- ADR-031（确定性保存）、ADR-032（EMU 契约）、ADR-033（表格与归属）、
  ADR-034（FONT-01 触发评审）。
- `docs/go-pptx 能力缺口补丁方案 V2.8.1-patch.md` 取代 V2.8-patch。

## Changed / Fixed

- `SavePlan.Write` 新增 `WriteOption`；`SaveToFile` 透传确定性配置。
- `docs/api-reference.md` 按新增 API 重新生成。
- D1b（CompressionStore/Deflate）与 FONT-01 保持 Deferred：下游 pdf2pptx 新建文档路径
  不需要跨来源压缩规范化；其 fontmap 迁移需第二个消费者。

## Verification

- `go test ./...`
- `go test -tags=corpus ./...`
- `go test -race ./pptx ./internal/opc`
- `go vet ./...`
- `GOOS=js GOARCH=wasm go build ./...`
- `scripts/coverage/gate.sh`
- API 冻结护栏 `TestAPIFrozen*`

## Compatibility

- **公共 API**：无移除、无改名、无语义变化；新增 API 均为追加式。
- **默认行为**：确定性保存默认关闭；`Rows` 表格路径与 legacy EMU 取整不变。
- **文件格式**：确定性模式只固定时间/元数据；不改变 Part 内容与 B1 保真语义。

## Known Limitations

- 三客户端（PowerPoint/WPS/LibreOffice）渲染金样仍依赖外部验证，当前完成结构级/XML 级守门。
- D1b 未实现：未修改 Part 保留源压缩方式；跨来源打包一致或统一 Store/Deflate 需后续触发。
- TABLE 对角线、表格样式矩阵、主题线引用未实现；两侧样式冲突不自动合并。
- Pt 重载只覆盖 TextBox/AutoShape/Picture；Pt 表格与其余 Spec 未实现。
- CAP-02 generation 段未实现。

## Feedback

问题/建议提交到 `github.com/F31/go-pptx/issues`。
