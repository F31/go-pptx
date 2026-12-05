# go-pptx v2.5.0 发布说明

> v2.4.4 后的编辑能力、批量 API、读取缓存与保存可观测性增量；公共 API 纯追加。

## 版本定位

v2.5.0 聚焦三件事：

1. 让真实 PPTX 的**读改写**更完整：非规范图表可增量更新，表格/单元格/几何补齐读写对称。
2. 让**批量与重复读取**更省：多形状样式单事务提交，关系流与样式链按 revision 缓存。
3. 让**保存前行为**可见：新增保存计划预览，不落盘即可查看 Part 动作与字节数。

## 新增能力

### 图表

- **非规范图表 `SetData` 增量更新**
  - 外部生成、客户端重写、带 `dPt`/趋势线/误差线/未知扩展的图表不再整体拒绝。
  - 只替换数据节点：`tx` / `cat` / `val` / `xVal` / `yVal` / `bubbleSize`。
  - 保留样式、数据标签、趋势线、误差线与未知扩展。
  - 系列数/叠加层结构变化仍返回 `ErrUnsupportedEdit`。

### 表格

- `TableShape.SetStyleID`
- `TableShape.SetStyleFlags`
- `Cell.Borders` / `Cell.SetBorders`
- `Cell.Fill` / `Cell.SetFill`
- `Cell.Margins` / `Cell.SetMargins`
- `Cell.Anchor` / `Cell.SetAnchor`

读取侧返回 `a:tcPr` 的显式值；样式库/主题回退仍由 `EffectiveCellStyle` 负责。

### 形状与批量

- `AutoShape.SetGeometry`
  - 修改预置几何，保留 `a:avLst`；自定义几何会被显式替换。
- `Slide.SetShapesFill`
- `Slide.SetShapesLine`
  - 多形状同一填充/线条，一次事务、一次 revision、失败零残留。

### 读取缓存

- `relsOf` 按 Part 缓存解析后的关系流。
- `styleEnv` 缓存 slide→layout→master→theme 链。
- 缓存随 revision 递增统一失效；同一 revision 内样式链/关系流只解析一次。

### 保存可观测性

- `Presentation.PreviewSave`
- `SavePreview`
- `SavePartPreview`
- `SavePartAction`

返回当前 revision 的 Part 计划：

- `copy` / `patch` / `add` / `delete`
- patch/add 的新字节数
- 变更 Part 清单
- 计划期诊断
- `AutoModifiedPending`：提示保存前仍会刷新 `core.xml` 修改时间

预览不写文件、不递增 revision、不修改 Part 字节。

## API 不变量 v2.4.4 → v2.5.0

| 项 | v2.4.4 | **v2.5.0** |
|---|---:|---:|
| 公共 API type 总数 | 221 | **224** |
| `// Stable:` 段落数 | 73 | **73** |
| Stable 符号数 | 96 | **96** |
| Stable 方法数 | 183 | **189** |
| 导出方法数 | 196 | **210** |
| 顶层函数数 | 44 | **44** |
| 错误哨兵数 | 17 | **17** |
| 常量数 | 164 | **168** |

## 验证

- `go test ./...`、`go test -tags=corpus ./...`、race、vet、gofmt、WASM/Windows 交叉构建通过。
- coverage gate PASSED：pptx **82.1%** / internal/opc **90.6%** / internal/chart **90.2%** / internal/ooxml **92.7%** / internal/document/geometry **90.7%** / internal/document/style **90.9%**。
- 无新增文件格式语义；非规范图表 `SetData` 为行为扩展，规范布局路径保持原语义。

## 暂缓

- 裸 XML / 任意节点编辑入口不开放，继续使用 typed accessor 与受控补丁。
- SmartArt、完整动画写入、OMML、连接符自动避障、原地保存仍未启用。
- 非规范图表 `SetData` 仍要求系列数/叠加层结构不变。
- 单元格 `Fill` 读写当前只覆盖纯色填充；渐变/图片填充继续通过诊断读取。
- 批量形状样式当前只覆盖填充与线条。
