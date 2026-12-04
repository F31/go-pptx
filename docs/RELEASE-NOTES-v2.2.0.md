# go-pptx v2.2.0 发布说明（草稿）

> 状态：开发中草稿。三客户端矩阵与 corpus/性能门禁已实测通过；发布前仍需人工查看截图。

## 版本定位

v2.2 是“从零生成基线”版本：把 go-pptx 从“打开模板精确修改”扩展到
“新建标准版式 → 克隆占位符 → 批量写形状 → 保存”的完整生成闭环。变更保持
纯追加式，现有 `AddSlide` / `Add*` 的默认行为不变。

## 新增能力

- 默认 4 个标准版式：Blank、Title Slide、Title and Content、Two Content。
- `AddSlideWithPlaceholders`：版式占位符克隆（跳过 latent，复用 shape ID 分配器）。
- `SlideSize` / `SlideSize()` / `WithSlideSize`：创建期尺寸读写与范围校验。
- `Slide.NewBatch` + `Batch.AddTextBox/AddAutoShape/AddTable` + `Batch.Commit`：
  一次事务、一次 revision、失败零残留。
- 创建侧富文本：`TextBoxSpec.Body` 的 insets/anchor/wrap/autofit；
  `ParagraphSpec` 的对齐/缩进/行距/段前段后/bullet/多 Run。

## 不变量

- 未修改 Part 仍按 B1 策略字节保留。
- Batch 失败不改变 revision 与页面内容。
- `AddSlide` 仍创建空 spTree；占位符克隆需显式入口。
- capability schema 仍为 `go-pptx.capability/1.0`。

## 已知限制

- Batch 首批仅 TextBox/AutoShape/Table；Picture/Chart 批量在后续批次。
- 不支持 buBlip/未知 bullet；图案填充与效果写入仍不在本版。
- 占位符克隆首版仅覆盖 p:sp（标题/正文/副标题）；图片/图表占位符不克隆。
- 非标准命名空间前缀的用户模板可能无法克隆占位符（显式拒绝）。
- 三客户端占位符显示差异需按金样清单记录。

## 三客户端矩阵

详见 [`docs/client-compat-matrix-v2.2.md`](./client-compat-matrix-v2.2.md)。6 个生成基线样本 × PowerPoint 16.0 / WPS 12.0 全部 `OPEN=ok SAVE=ok`；LibreOffice 24.2.7.2 生成 18 份 PDF/PNG 对照。截图、日志与重存文件在 `.l3-output/generation/`。

## 验证清单

- `go build ./...` / `go vet ./...` / `gofmt -l .`
- `go test ./...` / `go test -tags=corpus ./...`
- `go test -race ./pptx ./internal/opc`
- `scripts/coverage/gate.sh`
- API 冻结金样 7/7
- `BenchmarkBatchAddTextBox/1000` 与 `/5000`
- js/wasm、wasip1/wasm、arm64、windows 交叉构建

## 本轮实测结果（2026-12-04）

| 门禁 | 结果 |
|---|---|
| `go build ./...` / `go vet ./...` / `gofmt -l .` | 通过 |
| `go test ./...` | 全部包 ok |
| `go test -tags=corpus ./...` | 全部包 ok |
| `go test -race ./pptx ./internal/opc` | 通过 |
| `scripts/coverage/gate.sh` | PASSED（internal/document/text 91.4%） |
| API 冻结金样 | 183 types / 56 Stable sections / 149 Stable methods / 17 sentinels |
| `BenchmarkBatchAddTextBox/1000` | 14.5 ms/op（1x） |
| `BenchmarkBatchAddTextBox/5000` | 49.7 ms/op（1x） |
| js/wasm、wasip1/wasm、linux/arm64、darwin/arm64、windows/amd64 | 交叉构建通过 |
| 三客户端打开/重存/截图 | 12/12 通过（PowerPoint 16.0 / WPS 12.0 / LibreOffice 24.2.7.2） |
