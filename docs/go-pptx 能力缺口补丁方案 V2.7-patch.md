# go-pptx 能力缺口补丁方案（V2.6 → V2.7-patch）

> 文档类型：补丁设计与实施基线（草案）｜日期：2026-10-13｜版本：V2.7-patch（基于 go-pptx 完整设计方案 V2.6） 核心语言：Go｜核心约束：纯 Go、CGO\_ENABLED=0、无外部运行时强依赖 适用范围：为 pdf2pptx（PDF 转 PPTX）补齐 go-pptx 的“从零生成”能力缺口；不改变 go-pptx 的保真编辑主线与 xmlstore 架构。 本文定义目标、接口、验收与排期，不表示相关功能已经实现或完成兼容测试。OOXML 元素与数值范围均按我对规范的理解给出，实现前须对照 ECMA-376 正式文本核对。

**阅读导航：** 1 章说明目的与原则；2 章给出缺口总览；3 章逐项设计；4 章给出对 V2.6 各章的修订声明；5–8 章定义阶段、ADR、工作包与验收；9–10 章列风险与不做清单。

## 1. 目的、原则与与 V2.6 的关系

### 1.1 目的

pdf2pptx 需要把渲染结果写成真实可编辑的 PPTX，而 V2.6 的重点是“打开模板→精确修改→保真保存”。二者在以下方面存在缺口：自定义尺寸与批量建页、文本框与段落的精细控制、母版与版式创建、页面背景、精确表格、自定义几何、渐变与透明写入、带回退的矢量图片等。本补丁把这些缺口分解为可排期、可验收的工作包。

### 1.2 原则

1. **不动底座**：xmlstore 唯一权威状态、补丁优先、未修改 Part 透传、四层校验、资源预算全部沿用，新增能力不引入第二套写路径（ADR 002、013）。
2. **生成模式显式化**：从零生成时所有关键属性显式写入，不依赖继承、不依赖表格样式默认值，避免不同客户端默认值差异改变外观。
3. **显式失败**：超出声明范围的输入返回带诊断的错误（不支持或超限），由 pdf2pptx 降级，不静默改写。
4. **金样与客户端验证优先**：任何 E 档承诺须有金样与 PowerPoint、WPS、LibreOffice 的打开与渲染证据（V2.6 第 15 章）。
5. **最小子集起步**：只实现 pdf2pptx 实际需要的子集，不追求 OOXML 全集；子集边界写入能力矩阵与 capability manifest。

### 1.3 与 V2.6 的关系

本文采用“修订声明”方式：第 4 章逐章列出对 V2.6 的修改。与 V2.6 冲突时以本补丁的修订声明为准，待合并后升级为 V2.7。编号前缀与 V2.6 第 24 章一致。pdf2pptx 方案中的简写 `TBL-02`、`IMG-02` 分别对应本文的 `TABLE-02`、`IMAGE-02`。

## 2. 缺口总览

| 编号 | 缺口 | V2.6 现状 | 目标档位 | 优先级 | 阶段 | 工作包 | pdf2pptx 依赖 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| G1 | 自定义幻灯片尺寸与从零新建 | M1 最小新建，尺寸策略未展开 | E | P0 | MG0 | SLIDE-01 | P0 |
| G2 | 批量对象构建与性能 | 逐对象添加，未规定大规模基准 | E | P0 | MG0 | BULK-01 | P0 |
| G3 | 线条系统补全 | E（M3），定义不完整 | E | P0 | MG0 | LINE-02 | P0 |
| G4 | 文本框与段落精细控制 | M3 部分属性，文本框高级项 R（M6） | E | P0–P1 | MG0–MG1 | TEXT-04 | P0–P1 |
| G5 | 页面背景 | 未列入矩阵 | E | P1 | MG1 | BG-01 | P1 |
| G6 | 母版与版式创建/编辑 | LAYOUT-01 仅 R 档 | E | P1 | MG1 | LAYOUT-02 | P1 |
| G7 | 主题字体与颜色写入 | R | E（子集） | P1 | MG1 | THEME-02 | P1 |
| G8 | 精确表格写入 | TABLE-01（样式子集） | E | P2 | MG2 | TABLE-02 | P2 |
| G9 | 超链接 | 未列入矩阵 | E | P2 | MG2 | LINK-01 | P2 |
| G10 | 分组创建 | 存在 Group 对象，创建能力未展开 | E | P2 | MG2 | GRP-01 | P2 |
| G11 | 自定义几何写入 | R（M6） | R + E（最小子集） | P0（关键路径） | MG3 | GEOM-03 | P3 |
| G12 | 渐变与透明度写入 | R；E 常用渐变“后续” | E | P1 | MG3 | FILL-01 | P3 |
| G13 | 矢量图片回退、图片几何裁剪、格式约定 | IMAGE-01（PNG/JPEG） | E | P1 | MG3 | IMAGE-02 | P3 |
| G14 | 能力报告的“生成”段 | CAP-01 | E | P2 | MG4 | CAP-02 | P4 |

优先级：P0 阻塞下游主线或影响架构；P1 显著影响保真或可编辑性；P2 体验与完整性。G11 虽在 MG3 交付，但因为其工作量与客户端验证风险最大，建议在 MG0 即开始技术验证（填充规则与多客户端一致性）。

## 3. 逐项设计

### 3.1 SLIDE-01：自定义尺寸与从零新建

**目标**：创建任意尺寸的演示文稿，并支持批量添加页面。

```go
p, err := pptx.NewPresentation(
    pptx.WithSlideSize(pptx.SlideSize{CX: 12192000, CY: 6858000}), // EMU
    pptx.WithNotesSize(pptx.NotesSizeDefault),
)
s, err := p.AddSlide(layout)
```

- **OOXML**：`p:sldSz` 的 `cx`、`cy`，非标准比例时 `type="custom"`；`p:notesSz` 保持默认。
- **校验**：尺寸按规范的坐标范围检查（我的理解为约 914400–51206400 EMU，即 1–56 英寸，需核对），越界返回 `ErrOutOfRange`。
- **不确定点**：已有页面后改变尺寸不在本包范围，返回显式错误。
- **验收**：常见比例（16:9、4:3、A4 横竖）与自定义尺寸在三个客户端中打开且显示比例正确。

### 3.2 BULK-01：批量对象构建

**目标**：单页创建数千个对象时保持线性复杂度，并原子提交。

```go
b := slide.NewBatch()
b.AddText(textSpec); b.AddShape(shapeSpec); b.AddPicture(picSpec)
err := b.Commit() // 原子：失败不改变文档
```

- ID 分配摊销 O(1)，形状名称按规则生成，空间顺序等于追加顺序（z-order）。
- `Commit` 内一次性序列化 `spTree` 增量，并一次性执行校验，避免逐对象触发完整校验。
- 复用 xmlstore 的结构插入补丁，不引入第二套写路径（ADR 020）。
- **基准**：构建时间与对象数呈线性，不出现 O(n²)；单页 5000 对象、单文档 200 页的耗时与内存峰值纳入基准报告（阈值首轮基准后固化）。

### 3.3 LINE-02：线条系统补全

```go
type LineSpec struct {
    Width  int64            // EMU
    Fill   *FillSpec        // 纯色、渐变、无
    Dash   DashSpec         // 预设或自定义 []DashStop{D, Sp}
    Cap    LineCap          // flat / round / square
    Join   LineJoin         // round / bevel / miter(+limit)
    Head   *ArrowSpec       // 类型、宽、长
    Tail   *ArrowSpec
}
```

- **OOXML**：`a:ln`（`w`、`cap`、`cmpd`）、`a:prstDash`/`a:custDash`、`a:round`/`a:bevel`/`a:miter`、`a:headEnd`/`a:tailEnd`。
- 直线默认生成为连接线或线形状（按 go-pptx 现有 Connector 规则）；线宽 0 的处理与最小可见线宽策略由上层决定，本包不自动修改。
- **验收**：虚线、端点、连接、箭头在三个客户端渲染一致，差异记入客户端差异清单。

### 3.4 TEXT-04：文本框与段落精细控制

分两批：**TEXT-04a**（MG0，支撑逐行文本框）和 **TEXT-04b**（MG1，支撑段落、列表、竖排等）。

```go
type TextBoxSpec struct {
    Rect     Rect; Rotation float64
    Vertical VertMode            // horz / vert / eaVert
    Wrap     WrapMode            // None / Square
    Insets   Insets              // 显式，默认 0
    Anchor   Anchor; AnchorCtr bool
    Autofit  AutofitSpec         // None / Shrink(fontScale, lnSpcReduction) / ShapeToText
    NumCols  int; ColSpacing int64
    Paras    []ParaSpec
}
type ParaSpec struct {
    Align Align; MarL, Indent int64; Level int
    LnSpc, SpcBef, SpcAft Spacing // Pts 或 Pct
    Tabs []TabStop; Bullet BulletSpec // none / char / autoNum / blip
    Runs []RunSpec
}
type RunSpec struct {
    Text string; Size float64          // 磅，精度 0.01
    Bold, Italic Tri; Underline UnderlineKind; Strike StrikeKind
    Baseline int; Spacing float64      // 上下标偏移、字符间距（磅）
    Caps CapsKind; Fill *FillSpec; Outline *LineSpec
    Fonts FontSlots                    // Latin / EA / CS / Sym
    Lang string; Highlight *Color; Link *LinkSpec
}
```

- **OOXML**：`a:bodyPr`（`wrap`、`lIns/tIns/rIns/bIns`、`anchor`、`anchorCtr`、`vert`、`numCol`、`rot`）、`a:noAutofit`/`a:normAutofit`/`a:spAutoFit`、`a:pPr`（`algn`、`marL`、`indent`、`lnSpc`、`spcBef`、`spcAft`、`tabLst`、项目符号系列）、`a:rPr`（`sz`、`b`、`i`、`u`、`strike`、`baseline`、`spc`、`cap`、`a:ln`、`a:latin`/`a:ea`/`a:cs`/`a:sym`、`lang`）。
- **显式写入**：生成模式下内边距、自动适应、行距、字号、字体槽全部显式写出；中文运行同时设置 `ea` 与 `latin`，避免渲染器字体回退差异。
- **数值范围**：字号、间距、缩进按规范范围校验（字号 1–4000 磅、间距有正负上限，需核对），越界显式报错。
- **文本清洗**：过滤 XML 不允许的控制字符，软换行使用 `a:br`（保留该处 `rPr`），硬换段使用新段落。
- **注意**：行高与文本框高度由渲染器按内容计算，文本框尺寸不保证“精确相等”的显示范围，这是上层基线补偿与闭环校验的职责。
- **验收**：中英文、竖排、上下标、列表、制表位、多列在三个客户端的金样通过。

### 3.5 BG-01：页面背景

```go
slide.SetBackground(pptx.BgSolid(color))
slide.SetBackground(pptx.BgGradient(linearSpec))
slide.SetBackground(pptx.BgImage(img, pptx.Stretch))
layout.SetBackground(...); master.SetBackground(...)
```

- **OOXML**：`p:cSld/p:bg/p:bgPr`（填充加 `a:effectLst`）或 `p:bgRef`。
- 图片背景复用 IMAGE-01 的媒体暂存与去重；背景填充复用 FILL-01，故渐变背景随 FILL-01 交付。
- **验收**：纯色、图片背景在三个客户端渲染一致；版式与母版背景的继承关系经金样验证。

### 3.6 LAYOUT-02：母版与版式创建与编辑

```go
m := p.Master(0)
l, err := m.AddLayout(pptx.LayoutSpec{
    Name: "正文", Placeholders: []PlaceholderSpec{ {Kind: PhSlideNum, Rect: ...} },
    Shapes: []ShapeSpec{ ... }, Background: bg,
})
s, err := p.AddSlide(l)
err = p.RemoveUnusedLayouts()
```

- **OOXML**：`p:sldMaster`、`p:sldLayout`、`p:sldLayoutIdLst`（ID 起始值与唯一性按规范检查）、占位符（标题、正文、页码、日期、页脚）、`a:fld type="slidenum"`、最小 `p:txStyles`。
- 版式与母版的关系、ID 分配、关系闭包由 go-pptx 统一维护，创建后的 Part 同样纳入保真保存和四层校验（ADR 023）。
- 首版不支持修改已有模板母版的复杂样式，仅支持创建与删除未使用版式。
- **验收**：在 PowerPoint 中“重置幻灯片”“切换版式”操作不破坏内容；页码字段正确递增；WPS 与 LibreOffice 可打开并显示一致。

### 3.7 THEME-02：主题字体与颜色写入（子集）

```go
p.Theme().SetFonts(pptx.ThemeFonts{Major: FontSlots{...}, Minor: FontSlots{...}})
p.Theme().SetColors(pptx.ThemeColors{Dk1: ..., Lt1: ..., Accent1: ...}) // 12 色
```

- 只写字体方案与颜色方案，不修改 `a:fmtScheme`（样式矩阵仍为 R 档）。
- 作用：转换后的文档中“正文字体”“标题字体”可统一替换，利于编辑。
- **验收**：修改后引用主题字体的文本随之变化；未引用主题字体的显式字体不受影响。

### 3.8 TABLE-02：精确表格写入

```go
type TableSpec struct {
    Frame      Rect
    ColWidths  []int64; RowHeights []int64 // EMU，和须等于 Frame
    NoStyle    bool                        // 生成模式：不套用表格样式，不依赖标志位
    Cells      []CellSpec
}
type CellSpec struct {
    Row, Col, RowSpan, ColSpan int
    Paras   []ParaSpec
    Fill    *FillSpec
    Borders Borders // L、R、T、B、TlToBr、BlToTr，各为 *LineSpec
    Margins Insets; Anchor Anchor
}
```

- **OOXML**：`a:tbl`、`a:tblGrid`、`a:tr`（`h` 为最小行高）、`a:tc`（`gridSpan`、`rowSpan`、`hMerge`、`vMerge`）、`a:tcPr`（边距、`anchor`、`a:lnL/lnR/lnT/lnB/lnTlToBr/lnBlToTr`、填充）。
- **校验**：合并区域不重叠且不越界；被合并单元格由库自动补齐占位单元格；列宽之和、行高之和与框一致。
- **关键注意**：行高在渲染器中是**最小值**，内容过多时行会被撑高，改变整体高度。上层必须通过文字度量与闭环校验保证内容不溢出，go-pptx 不做补偿。
- **性能**：单表单元格数基准（如 1 万）、构建与保存耗时纳入基准报告。
- **验收**：无线边框、仅部分边框、合并、跨列标题、对角线边框在三个客户端的金样一致。

### 3.9 LINK-01：超链接

```go
run.SetLink(pptx.URLLink("https://example.com"))
shape.SetLink(pptx.SlideLink(slideIndex))
```

- **OOXML**：`a:hlinkClick`（位于 `a:rPr` 或 `p:cNvPr`），外部链接使用外部关系（`TargetMode="External"`），页面跳转使用 `action="ppaction://hlinksldjump"` 加幻灯片关系。
- **安全**：协议白名单（`http`、`https`、`mailto`，可配置扩展），拒绝 `javascript:`、`file:`、`vbscript:` 等；URL 长度与数量受资源预算约束；同一 URL 在文档内复用关系。
- **验收**：文本与形状链接在三个客户端可点击；非法协议显式失败。

### 3.10 GRP-01：分组创建

```go
g, err := slide.AddGroup(pptx.GroupSpec{Rect: r, Children: children})
```

- 创建时令子坐标系等于页面坐标（`chOff` 等于 `off`，`chExt` 等于 `ext`），使子元素坐标即为页面坐标，避免二次变换误差；组矩阵语义沿用 V2.6 第 8 章。
- 嵌套深度与子元素数量受预算约束；空组不允许创建。
- **验收**：嵌套组、带旋转翻转的组在三个客户端的包围盒与渲染一致；`WorldQuad()` 与实际一致。

### 3.11 GEOM-03：自定义几何写入（最小子集）

```go
type GeometrySpec struct { Paths []PathSpec }
type PathSpec struct {
    W, H   int64        // 路径坐标空间
    Fill   PathFill     // norm / none
    Stroke bool
    Cmds   []PathCmd    // Move、Line、Cubic、Quad、Close（ArcTo 可选）
}
shape, err := slide.AddCustomShape(pptx.CustomShapeSpec{Rect: r, Geom: geom, Fill: f, Line: ln})
```

- **OOXML**：`a:custGeom` 内含 `a:pathLst`、`a:path`（`w`、`h`、`fill`、`stroke`）以及 `a:moveTo`、`a:lnTo`、`a:cubicBezTo`、`a:quadBezTo`、`a:close`；`a:avLst`、`a:gdLst` 保持空，不写入 guide 公式（ADR 017）。图片形状的几何裁剪使用同一结构。
- **约束**：坐标为整数；`NaN`、无穷与越界值拒绝；单路径点数、总路径点数、路径数受 `MaxPathPoints` 等预算约束；`w/h` 为零拒绝。
- **关键不确定点（须在 MG0 做技术验证）**：PDF 有非零环绕与奇偶两种填充规则，而 DrawingML 的填充规则表达方式、同一 `a:path` 内多个子路径的叠加行为在不同客户端是否一致，我不能凭记忆确定。验证方案：构造包含嵌套环、相交路径、方向相反子路径的金样，在 PowerPoint、WPS、LibreOffice 中逐一渲染，记录差异；若不一致，约定由 pdf2pptx 对路径做方向规整，并对仍无法一致的情形区域栅格化。
- **档位**：读取保持 R（V2.6 的 M6），写入为 E 的最小子集；不支持的命令显式失败。
- **验收**：直线、曲线、封闭多边形、带孔洞形状、虚线描边在三个客户端渲染与参考图一致；PowerPoint 中进入「编辑顶点」可正常操作。

### 3.12 FILL-01：渐变与透明度写入

```go
type FillSpec struct {
    Kind   FillKind // None / Solid / Linear / Path
    Solid  *SolidFill     // Color + Alpha
    Linear *LinearGrad    // Angle, Scaled, Stops
    PathG  *PathGrad      // circle/rect/shape, FocusRect, Stops
}
type GradStop struct { Pos int; Color Color; Alpha float64 }
```

- **OOXML**：`a:solidFill`、`a:gradFill`（`a:gsLst`、`a:gs pos`、`a:lin ang scaled` 或 `a:path`、`rotWithShape`）、`a:alpha`（位于颜色元素内）。
- **约束**：色标至少 2 个、位置 0–100000 且递增、数量受上限约束；透明度精度为千分之一百分比；颜色仅支持 sRGB（`a:srgbClr`），不写入方案色。
- **覆盖范围**：形状填充、线条填充、文字填充、页面背景；**不含**图案填充与图片填充（图片作为图片形状处理）。
- **近似说明**：PDF 径向渐变（两圆心）超出 DrawingML 路径渐变表达能力，由 pdf2pptx 近似或栅格化；本包只负责正确写入。
- **验收**：线性、路径渐变、多色标、带透明色标在三个客户端渲染一致；透明度叠加顺序一致。

### 3.13 IMAGE-02：矢量图片回退、几何裁剪与格式约定

```go
pic, err := slide.AddPictureWithSVG(pptx.SVGPictureSpec{
    SVG: svgBytes, Fallback: pngBytes, Rect: r, AltText: "...",
})
pic.SetGeometry(geom)            // 几何裁剪，使用 GEOM-03 的几何
pic.SetCrop(pptx.Crop{L, T, R, B}) // 矩形裁剪
```

- **OOXML**：主 `a:blip` 指向 PNG 回退；`a:extLst` 内的 SVG 扩展元素引用 SVG 图片关系（扩展 URI 与命名空间须以客户端导出的真实样本为准，不凭记忆写死）。
- **安全**：SVG 视为不可信输入，只存储不解析、不执行；校验拒绝 `script`、外部引用、`foreignObject`；大小受预算约束（ADR 019）。
- **格式矩阵**：写入支持 PNG、JPEG、GIF、BMP、TIFF、EMF、WMF、SVG（带回退）；JPEG2000、JBIG2、CCITT 不支持，由上游转码；CMYK JPEG 写入时产生诊断（部分渲染器显示异常），建议上游转 RGB。
- **其他**：内容哈希去重限定安全媒体类型（沿用 V2.6）；不隐式重采样；可选图片透明度调整（`a:alphaModFix`）。
- **验收**：在支持 SVG 的客户端显示矢量，不支持的客户端显示回退图；几何裁剪与矩形裁剪渲染一致。

### 3.14 CAP-02：能力报告的“生成”段

capability manifest 的 `schemaVersion` 升至 2，新增 `generation` 段，向后兼容读取：

```json
{
  "schemaVersion": 2,
  "generation": [
    {"feature": "geom.custom.write", "level": "E", "limits": {"maxPathPoints": 20000}},
    {"feature": "fill.gradient",     "level": "E", "kinds": ["linear", "path"]},
    {"feature": "image.svg.fallback","level": "E"},
    {"feature": "table.exact",       "level": "E", "limits": {"maxCells": 10000}}
  ]
}
```

pdf2pptx 在启动时读取该段，对缺失或受限的能力自动降级并写入转换报告；报告字段、限制值与稳定错误码随发布冻结。

## 4. 对 V2.6 各章的修订声明

| V2.6 章节 | 修订内容 |
| --- | --- |
| 1.2 开发约束 | 增加“生成模式”约定：从零生成时关键属性显式写入 |
| 2.2 文件和运行时边界 | 新增：自定义尺寸创建、母版与版式创建、SVG 回退写入 |
| 2.3 能力矩阵 | 按下表修订相关行，并新增若干行；新增“MG 阶段”列映射 |
| 5 公共 API | 新增 `NewPresentation` 选项、`Batch` 接口、`Background`、`Theme`、`Master/Layout` 创建接口 |
| 8 形状、几何与图片 | 新增 8.2 自定义几何写入、8.3 分组创建、8.4 图片扩展（SVG 回退、几何裁剪、格式矩阵） |
| 9 表格与图表 | 9.1 增加“精确表格写入模式”（不依赖样式） |
| 12.2 / 20.4 | 能力报告增加 `generation` 段，schemaVersion=2，错误码补充 |
| 13 安全与资源控制 | 新增预算项：`MaxPathPoints`、`MaxBatchObjects`、`MaxSVGBytes`、`MaxLinks` 等 |
| 15 测试矩阵 | 增加生成能力的金样、往返读取、三客户端渲染对照 |
| 16 分阶段交付 | 新增 MG0–MG4 并行轨道（见第 5 章） |
| 17 关键决策记录 | 新增 ADR 016–023（见第 6 章） |
| 24 工作包 | 新增 14 个工作包（见第 7 章） |

### 4.1 能力矩阵修订行

| 特性 | V2.6 | 补丁后 |
| --- | --- | --- |
| 自定义几何 | R，M6 | R（M6）加 E 最小写入子集，MG3 |
| 渐变与图案填充 | R；E 常用渐变（后续） | 渐变 E（线性、路径）加透明度，MG3；图案填充仍 R |
| 线条系统 | E，M3 | E，定义补全（`custDash`、端点、连接、箭头），MG0 |
| 文本框高级项 | R；E 子集，M6 | E，MG0–MG1 提前并扩展 |
| 主题样式矩阵 | R，M3 | R 不变；新增“主题字体与颜色方案写入”E 子集，MG1 |
| 图片 | PNG/JPEG 添加替换 | 新增：矢量回退、几何裁剪、格式矩阵，MG3 |
| 新增行：页面背景 | — | E，MG1 |
| 新增行：母版与版式创建 | — | E，MG1 |
| 新增行：超链接 | — | E，MG2 |
| 新增行：分组创建 | — | E，MG2 |
| 新增行：自定义尺寸与批量构建 | — | E，MG0 |

## 5. 新增阶段：生成能力轨道（MG）

MG 轨道与 V2.6 的 M0–M8 并行，不改变 M0–M2 的 MVP 优先级。估算沿用 V2.6 口径（含金样与客户端验证）；与 M3 的线条、表格、文本属性重叠部分取代原估算，不重复计入。

| 阶段 | 交付物 | 依赖与验收 | 估算 | 支撑 pdf2pptx |
| --- | --- | --- | --- | --- |
| MG0 | SLIDE-01、BULK-01、LINE-02、TEXT-04a；同时启动 GEOM-03 的填充规则技术验证 | 依赖 M1；逐行文本框、直线、矩形、图片形成可打开的 PPTX | 3–5 人周 | P0 |
| MG1 | TEXT-04b、BG-01、LAYOUT-02、THEME-02 | 依赖 MG0、IMAGE-01；母版与版式创建通过三客户端验证 | 5–8 人周 | P1 |
| MG2 | TABLE-02、LINK-01、GRP-01 | 依赖 MG1、TABLE-01；精确表格与分组金样通过 | 4–6 人周 | P2 |
| MG3 | GEOM-03、FILL-01、IMAGE-02 | 依赖 MG0 的技术验证；自定义几何与渐变三客户端渲染一致 | 6–10 人周 | P3 |
| MG4 | CAP-02、与 pdf2pptx 联调金样 | 依赖 MG0–MG3、CAP-01 | 1–2 人周 | P4 |

MG0–MG4 合计约 19–31 人周。任一阶段延期时，pdf2pptx 对应能力按降级路径先行，不阻塞整体交付。

## 6. 新增关键决策记录

| ADR | 决策 | 原因 |
| --- | --- | --- |
| 016 | 生成能力以并行轨道 MG 推进，不改变 M0–M2 优先级 | 保护既定 MVP，避免范围膨胀 |
| 017 | 自定义几何写入仅限最小命令子集，不写 guide 公式 | 控制复杂度，覆盖 PDF 路径需求即可 |
| 018 | 生成模式下关键属性全部显式写入，不依赖继承与表格样式 | 避免客户端默认值差异改变外观 |
| 019 | SVG 视为不可信输入，只存储不解析，严格校验 | 防止脚本与外链风险 |
| 020 | 批量构建原子提交，复用 xmlstore 结构插入补丁 | 不引入第二套写路径（与 ADR 002 一致） |
| 021 | 渐变覆盖线性与路径渐变加透明度，不含图案填充 | 覆盖 PDF 转换需求，控制验证成本 |
| 022 | 超链接协议白名单，默认仅 http、https、mailto | 防止恶意链接 |
| 023 | 母版与版式创建走受控 API，创建的 Part 纳入保真保存与四层校验 | 与既有可靠性约束一致 |

## 7. 开发工作包与完成标准

| 编号 | 工作包 | 前置 | 完成标准 |
| --- | --- | --- | --- |
| SLIDE-01 | 自定义尺寸与新建演示文稿 | OPC-02、SAVE-02、MODEL-01 | 常见与自定义尺寸三客户端打开正确 |
| BULK-01 | 批量构建与原子提交 | MODEL-01、XML-02 | 线性复杂度基准通过，失败不改变文档 |
| LINE-02 | 线条系统补全 | MODEL-01、XML-02 | 虚线、端点、连接、箭头金样通过 |
| TEXT-04 | 文本框与段落精细控制（a/b 两批） | TEXT-01、STYLE-01 | 04a：逐行文本框金样；04b：段落、列表、竖排、多列金样 |
| BG-01 | 页面背景 | MODEL-01、IMAGE-01 | 背景继承与渲染金样通过 |
| LAYOUT-02 | 母版与版式创建与删除 | MODEL-01、XML-02、SAVE-02、STYLE-01 | 切换版式与重置幻灯片不破坏内容 |
| THEME-02 | 主题字体与颜色写入 | STYLE-01 | 主题引用文本随之变化 |
| TABLE-02 | 精确表格写入 | TABLE-01、TEXT-04 | 边框、合并、对角线金样通过 |
| LINK-01 | 超链接 | TEXT-01、OPC-02 | 协议白名单与点击跳转金样通过 |
| GRP-01 | 分组创建 | GEOM-01、MODEL-01 | 嵌套与旋转翻转金样通过 |
| GEOM-03 | 自定义几何写入（最小子集） | GEOM-01、XML-02 | 填充规则验证结论固化；三客户端金样通过 |
| FILL-01 | 渐变与透明度写入 | STYLE-01、XML-02 | 线性、路径渐变与透明色标金样通过 |
| IMAGE-02 | SVG 回退、几何裁剪、格式矩阵 | IMAGE-01、MEDIA-01、GEOM-03 | SVG 安全校验与回退显示通过 |
| CAP-02 | 能力报告“生成”段 | CAP-01、各 MG 工作包 | schema v2 与向后兼容测试通过 |

前置任务未通过时不得标记依赖功能完成。

## 8. 验收与金样

### 8.1 客户端矩阵

PowerPoint（桌面，目标版本待定）、WPS 演示、LibreOffice Impress；每个 E 档特性至少在前两者验证，在 LibreOffice 作为开源对照记录差异。差异清单随版本发布，不得隐瞒。

### 8.2 验收流程

1. 由规格（Spec）生成 PPTX；
2. go-pptx 读回并与 Spec 对照，验证往返一致；
3. 四层校验通过，其他未改动 Part 保持字节不变；
4. 三客户端打开无修复提示，渲染截图与参考图对照；
5. 与 pdf2pptx 共享的联调金样通过。

### 8.3 发布硬门槛

- 纯 Go 构建通过；
- 每个 E 档特性均有金样与客户端证据；
- 批量构建与大表格基准达到约定；
- 新增预算项与恶意输入用例（超大路径、恶意 SVG、非法链接）全部通过；
- capability manifest v2 与实际能力一致；
- 许可审计通过。

## 9. 风险

| 风险 | 影响 | 缓解 |
| --- | --- | --- |
| 填充规则在不同客户端表现不一致 | 复杂路径外观错误 | MG0 即做技术验证；路径方向规整；无法一致则栅格化 |
| WPS 对部分扩展（SVG 回退、路径渐变）渲染差异 | 保真度下降 | 双客户端金样；差异清单；上层降级 |
| 行高与文本框尺寸由渲染器计算 | 表格与文本溢出 | 上层闭环校验，go-pptx 不做补偿 |
| 字体回退差异 | 换行与宽度变化 | 显式写入字体槽；字体映射与字宽补偿由上层负责 |
| 大页面性能 | 保存慢、内存高 | BULK-01 基准；对象数预算；上层降级 |
| 规范细节记忆有误 | 写出不合规 OOXML | 所有数值范围与扩展结构以规范与真实客户端样本为准，MG 验收含校验器 |

## 10. 不做与延后

不做或延后：图案填充、嵌入字体写入、阴影与发光等效果写入、文字扭曲、SmartArt、从 PDF 还原原生图表、动画、OOXML 数学公式。上述项如有需求，按 V2.6 第 2.4 节“立项过滤器”另行评审。

## 附录 A 版本变更记录

| 版本 | 日期 | 变更 |
| --- | --- | --- |
| V2.7-patch | 2026-10-13 | 初版：14 个能力缺口、MG0–MG4 并行轨道、ADR 016–023、14 个工作包、对 V2.6 各章的修订声明 |

## 附录 B 参考依据

- ECMA-376（Office Open XML）：PresentationML 与 DrawingML 相关部分；
- go-pptx 完整设计方案 V2.6；
- pdf2pptx 完整设计方案 V1.0 与 go-pdf 完整设计方案；
- 三个目标客户端导出的真实样本文件（作为扩展结构与数值范围的核对依据）。
