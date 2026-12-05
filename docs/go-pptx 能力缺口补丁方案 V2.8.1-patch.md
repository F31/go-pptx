# go-pptx 能力缺口补丁方案 V2.8.1-patch

> 文档类型：V2.8-patch 修订与实施状态｜日期：2026-10-20｜取代：V2.8-patch
> 适用范围：DETER-01、UNIT-01、TABLE-02/02a、FONT-01 候选。
> 本文只记录已冻结决策与已实现状态，不表示三客户端渲染金样已完成。

## 1. 对 V2.8-patch 的修订

| 项 | V2.8-patch | V2.8.1 |
| --- | --- | --- |
| ADR 编号 | 024–027 | **031–034**（031 确定性保存、032 EMU 契约、033 表格、034 FONT 触发评审） |
| capability | 要求 generation 段 | 保持 schema 1.0，特性追加进现有 `Features`；generation 随 CAP-02 后期补登 |
| TABLE-02a | 独立 P1，依赖 TABLE-02 | **与 TABLE-02 合并交付**；先最小写入面，再归属辅助 |
| TABLE 范围 | 含对角线 | 首版四向边框 + dash + 纯色填充 + 合并 + 边距/锚点；后续已补双对角线 + 内置 styleId，样式矩阵延后 |
| FONT-01 触发 | TPL-01 立项或第二消费者 | 收紧为「pdf2pptx 之外第二个字体解析消费者，或 TPL-01 真正做字体解析」 |
| DETER-01 | 一个工作包 | 拆为 D1a（元数据确定性）/ D1b（压缩规范化，需求触发）；D1c 编辑路径确定性 |
| UNIT-01 | 统一取整 | 新旧双轨：legacy `EMUFromPoints/Inches` 保持 `math.Round`；新 `PtRect` 用 `RoundToEven` |

## 2. 已实现状态

### DETER-01a：确定性保存（已完成）

- `pptx.WithDeterministicSave(DeterministicSpec{FixedTime})`，默认关闭。
- 固定新建/补丁条目的 ZIP 时间与压缩参数；raw 条目固定 DOS 时间并剔除时间类 Extra，
  保留源 Method 与原始压缩帧。
- 库代管 `dcterms:modified` 使用 `FixedTime`；显式 Modified 保留。
- `SaveReport.Deterministic` 标记本次保存。
- 承诺边界：**同一输入包字节 + 同一文档状态**。

### DETER-01c：编辑路径确定性（已完成）

- 媒体去重、音视频查找、版式来源等 map 早退遍历按 PartName 排序。
- `SavePlan.Diagnostics` 按 `(Part, Code, Message)` 稳定排序。
- 生成脚本重复执行测试通过。

### D1b：压缩规范化（Deferred）

复核 pdf2pptx V1.3：其生成路径为「新建演示文稿」，不依赖外部模板包；新建条目全部由
go-pptx 写出，D1a 已固定其 Deflate 参数与时间戳，没有 raw 源帧。当前无跨来源打包或
Store 输出需求，D1b 保持 Deferred。触发条件：下游提交跨来源打包一致性用例，或明确要求
Store/固定 Deflate 级别。

### UNIT-01：EMU 取整契约（首批完成）

- 新增 `PtRect`：`RoundToEven`、先取整边界再推导尺寸、半开区间、NaN/Inf/反向/溢出报错。
- 新增 `Slide.AddTextBoxPt` / `AddAutoShapePt` / `AddPicturePt`，转换后转调既有 EMU 路径。
- `FitOriginalSize` 只取左上角。
- legacy `EMUFromPoints/EMUFromInches` 未改，存量坐标零回归。
- Table/Chart/Video/Audio 的 Pt 重载等真实消费者出现后再追加；`PtInset` 随 TABLE 边距
  扩展再引入。

### TABLE-02 + TABLE-02a（已完成）

- `TableSpec.Cells` 结构化创建，与 `Rows` 互斥；稀疏单元格自动补空。
- `CellSpec` / `BorderSpec` / `CellBordersSpec` / `CellFillSpec` / `CellMargins`：
  四向边框（solid/dash）、纯色填充、创建期合并、边距、锚点。
- `AssignGridBorders(rows, cols, edges)`：按边界索引唯一归属；重复/越界返回
  `ErrValidationFailed`。
- `GridBorders.ApplyToCells`：合并区只取外边界，内部边不写。
- 未实现：表格样式矩阵、主题线引用、两侧样式冲突自动合并。

### FONT-01（Deferred）

复核 pdf2pptx V1.3：其 `internal/fontmap` 已规划字体映射与字宽补偿，且明确「映射表结构
上移」需第二个消费者；go-pptx TPL-01 当前没有目标环境字体解析。结论：FONT-01 暂不立项，
见 ADR-034。

## 3. 能力清单

| 特性 Key | 状态 | 说明 |
| --- | --- | --- |
| `save.deterministic` | Supported | 固定时间/元数据；保留源压缩 |
| `unit.rounding` | Partial | Pt 首批三个入口；其余按消费者追加 |
| `table.exact_write` | Partial | 四向+双对角线边框/填充/合并/归属/styleId；样式矩阵未实现 |

capability schemaVersion 仍为 `go-pptx.capability/1.0`。

## 4. 验收与遗留

已完成：

- `go test ./...`、`go test -tags=corpus ./...`、`go test -race ./pptx ./internal/opc`；
- `go vet ./...`、WASM 构建、覆盖率门槛；
- 确定性重复保存、raw header、生成重放、Pt tie-case/错误、表格样式/合并/归属测试；
- API 冻结与 `docs/api-reference.md` 重新生成。

遗留（非本轮阻塞）：

- 三客户端（PowerPoint/WPS/LibreOffice）渲染金样需外部验证；
- D1b、FONT-01 保持触发式；
- CAP-02 generation 段未实现；
- TABLE 样式矩阵、Pt 表格与其余 Spec 重载未实现。

## 5. 修订历史

| 版本 | 日期 | 说明 |
| --- | --- | --- |
| V2.8.1-patch | 2026-10-20 | 采纳 ADR 031–034；记录 D1a/D1c、UNIT-01 首批、TABLE-02/02a 完成；D1b/FONT-01 触发评审结论 |

## Update 2026-12-04: v2.3 视觉写入落地

`FILL-01`（solid/linear/path gradient + alpha）、`LINE-02`（dash/cap/join/arrow）、
`BG-01`（slide/layout/master 背景）、`IMAGE-02`（矩形裁剪/格式矩阵/SVG fallback）、
`THEME-02`（字体与 12 色写入）、`LAYOUT-02`（现有 master 上的版式创建/未使用清理）
与 Batch Picture/Chart 已在 v2.3 开发分支完成。仍延后：pattern fill、innerShdw/fillOverlay/blur、
几何裁剪（依赖 `GEOM-03`）、新 master 创建、表格样式矩阵。

## Update 2026-12-04: v2.4 超链接与自定义几何

`LINK-01`（形状/文本 Run 外部 URL + 内部页面跳转，协议白名单与 rels 复用）与
`GEOM-03` 首批（`AddCustomShape` 的 moveTo/lnTo/cubicBezTo/quadBezTo/close）
已完成；PowerPoint 16 / WPS 12 / LibreOffice 24.2 打开/重存/PDF 验证通过。
分组 `GRP-01`（AddGroup/Ungroup）、连接符端点绑定、图片几何裁剪
（PictureShape.SetCropGeometry）与 custGeom arcTo/guides 也已落地；
圆环图、面积图、雷达图、3D 柱、散点图、气泡图、图片透明度、页面坐标
freeform 与 Catmull-Rom 平滑（含 Tension/RDP 简化）、最小二乘贝塞尔拟合、guide 公式求值、柱+线/面积组合、line/area
次坐标轴、柱状堆叠分组、OLE 嵌入/链接、图例位置/逐系列隐藏/字号/overlay/字体族、
坐标轴标题及字号/字体族/旋转、图例手工布局、次值轴标题、图例边框/填充也已落地；仍延后：压感解析、其他组合/多线多轴、连接符自动避障、
alpha mask 几何、图例边框/布局、OLE 激活控制与 SmartArt；阴影/发光/柔边/倒影写入已落地（innerShdw/fillOverlay/blur 仍延后）。连接符站点锚定（rect/roundRect/ellipse）已落地；自动避障因 PowerPoint 拒收 custGeom 连接符暂缓。
