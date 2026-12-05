## Context

v2.2.0 已发布生成基线：4 个标准版式、`AddSlideWithPlaceholders`、`SlideSize`、`Batch` 与创建侧富文本。当前缺口集中在“生成物外观”：

- 形状 `/ filler / line` 只有读侧，`FillInfo` / `LineStyle` 不提供写入口；V2.7 `LINE-02` 为 P0，`FILL-01` 为 P3 但被 BG/IMAGE 复用。
- 页面背景无 API；图片只接受 PNG/JPEG（`internal/document/media/media.go:158-201`）。
- 主题字体/颜色与版式创建缺少写侧；`LayoutRef` 只有 `Name()`。
- `Batch` 首批不含 Picture/Chart（`pptx/batch.go`）。
- 生成类客户端差异最大的是渐变、透明、SVG fallback、背景继承与版式切换，必须金样先行。

python-pptx 的 `shape.fill` / `shape.line` / `slide.background` / `picture.crop` 是这层最直接参照；但 go-pptx 继续保留字节保真编辑与 `editplan` 单事务，不改为整包重写。

## Goals / Non-Goals

**Goals:**

- 形状/线条、页面背景、图片、主题/版式、Batch 媒体/图表形成可用写侧闭环。
- 新增写侧复用现有读侧 DTO 或最小映射，所有改动走既有 `editplan`。
- 新增资源预算：`MaxGradientStops`、`MaxSVGBytes`、`MaxBackgroundMediaBytes`、`MaxLayouts`。
- 每类能力至少一组往返测试 + 三客户端金样；差异进入 `client-compat-matrix`。

**Non-Goals:**

- 不做 pattern fill、effect/3D/阴影写入、图片填充。
- 不做 `LINK-01` 超链接、`GRP-01` 分组、`GEOM-03` 自定义几何写入。
- 不做新 master 创建；LAYOUT-02 只允许在现有 master 上创建/删除 layout。
- 不做全量格式解码：EMF/WMF 只做尺寸探测与原始字节写入，不渲染。
- 不做 SmartArt、公式、嵌入字体、OLE、批注、主题 `fmtScheme` 写入。

## Decisions

### 1. 写侧 DTO：新增最小 spec，不把读侧 `FillInfo` 当输入

新增 `FillSpec`、`LineSpec`、`BackgroundSpec`、`Crop`、`ThemeFonts`、`ThemeColors`、`LayoutSpec`、`PlaceholderSpec`、`SVGPictureSpec`。

- `FillSpec` 复用 `ColorSpec` 与新的 `GradientStopSpec`（颜色 + alpha），不直接复用 `GradientFill`（读结果含诊断/未知字段）。
- `LineSpec` 复用 `FillSpec` 作为线填充，复用既有 `LineEnd` 语义；dash/join/cap 用显式 enum。
- 所有 spec 字段为显式值/指针；零值不写 XML，保持“未提及 = 不动”。

**理由：** 输入意图与读解析结果分离，避免把 partial/unknown 状态回写；与 v2.2 `BodyProps` 的 Optional 语义一致。

### 2. 填充编码集中到 internal/document/geometry

新增 `BuildFillFragment(prefix, FillSpec)` 与 `BuildLineFragment(prefix, LineSpec)`，返回 `a:solidFill` / `a:gradFill` / `a:ln` 片段。`SetFill/SetLine` 只负责定位 `p:spPr` 与替换/插入子元素，复用 `xmlstore` 补丁。

**理由：** 背景、线条、未来文本填充都共用同一编码；避免三处重复 schema 细节。

### 3. 背景 API 三层共享同一 BackgroundSpec

`Slide.SetBackground(BackgroundSpec)`、`LayoutRef.SetBackground(BackgroundSpec)`、`MasterRef.SetBackground(BackgroundSpec)` 共享 `p:bg` 写入。`BackgroundSpec` 支持 `FollowMaster`、solid/gradient、image + stretch/tile。

- 图片背景在提交期暂存 media Part；复用现有 hash 去重与 `relsOf` 规划。
- 写入 `p:bgPr` 的 fill + effectLst（effectLst 仅保留空/不写）；`p:bgRef` 仅在 follow-master/主题引用场景使用。
- 读取新增 `Slide.Background()` / `LayoutRef.Background()`，返回本地/继承状态。

**理由：** 背景与填充共用颜色/渐变校验；图片背景复用媒体安全链。

### 4. MasterRef + AddLayout 是最小版式写侧

新增 `MasterRef`（绑定 `Presentation` 与 master part），`Presentation.Master(index)`；`MasterRef.AddLayout(LayoutSpec)` 只创建 layout，不创建 master。创建流程在 `MultiPartPlan` 中一次性写入：

- layout XML（名称、可选背景、占位符、形状）、layout→master rels；
- master 的 `p:sldLayoutIdLst`（ID 起点按现有最大值 +1，检查上限）；
- master→layout rels 与 `[Content_Types].xml` Override；
- 失败回滚 pending parts/rels。

`RemoveUnusedLayouts` 仅删除无 slide rels 引用、无其它 layout 引用的 layout；保留标准四版式。

**理由：** 真实需求是模板定制与未使用版式清理；“新建 master”超出 v2.3 风险预算。

### 5. 图片格式矩阵以头部探测 + 原样存储为主

- PNG/JPEG/GIF 用标准库 `DecodeConfig`；BMP/TIFF/EMF/WMF 用头部尺寸解析；SVG 只解析安全白名单，不解析几何。
- 不支持的格式显式 `ErrUnsupportedFormat`；不隐式重采样；CMYK JPEG 产生诊断。
- 矩形裁剪写 `a:srcRect`；几何裁剪依赖 `GEOM-03`，本变更只保留结构入口/返回 `ErrUnsupportedEdit`，避免半实现。
- SVG+fallback 的扩展 URI 必须用真实 PowerPoint/WPS 导出样本确认后再冻结，不能凭记忆写死。

**理由：** 零依赖约束；格式矩阵只承诺可安全探测/存储的类型。

### 6. Batch 扩展复用现有单事务语义

`Batch` 增加 `AddPicture` / `AddChart`，在 Add 阶段完成媒体探测、hash 去重、chart workbook 校验；Commit 一次写 slide + media/chart Parts + rels。任何失败丢弃 pending，revision 不变。

**理由：** v2.2 已证明多个 `AppendChild` patch 同一提交可行；媒体/图表只是多 Part 扩展，不改变 Batch 语义。

### 7. 主题写入只碰字体与 12 色

`Presentation.Theme()` 返回主题句柄（找不到时显式错误）。`SetFonts` 写 `a:majorFont/a:minorFont` 的 latin/ea/cs；`SetColors` 写 `a:clrScheme` 12 色。`a:fmtScheme` 与 extLst 原样保留。

**理由：** 覆盖“统一替换标题/正文字体”的真实需求，不引入样式矩阵写入。

## Risks / Trade-offs

- 渐变/alpha 在 WPS/旧 PowerPoint 的渲染差异 → 每个渐变形态一组三客户端金样；差异写入矩阵。
- 背景继承在“重置幻灯片/切换版式”后可能丢失 → 与 LAYOUT-02 金样一起验证。
- 版式创建破坏现有 layout ID/rels → 单事务 + ID 冲突显式失败；创建后跑 Validate 与四层校验。
- SVG 扩展 URI 不确定 → 先用真实客户端导出样本验证；未确认前不冻结写死。
- 格式矩阵探测边界（EMF/WMF）→ 只支持有可靠头部字段的类型，其余显式拒绝。
- Batch 媒体多 Part 原子性 → 媒体暂存 + `MultiPartPlan`；失败零残留测试必须覆盖。
- 主题写入可能影响所有主题引用文本 → 金样覆盖主题字体/颜色与显式字体隔离。
- 零依赖下 TIFF/EMF/WMF 仅探测尺寸 → 文档明确“可写入不保证所有客户端渲染”。

## Migration Plan

- 纯追加式：既有 `Fill()`/`Line()`/`PictureSpec`/`Batch` 行为不变。
- `PictureSpec` 新增 `Crop` 字段；零值不写。
- `Batch` 新增方法；既有方法签名不变。
- 新公开类型按 ADR-015 更新 API 金样与 `docs/api-reference.md`。
- 回滚策略：删除新 API 与新增 writer，保留 v2.2 路径；无数据迁移。

## Open Questions

- SVG 扩展的 `a:ext uri` 与命名空间以哪个客户端导出样本为冻结基准？
- `BackgroundSpec` 是否同时暴露 `Background()` 读取，还是只写？（设计倾向提供读取，便于模板验证。）
- `LayoutSpec` 的 layout ID 由调用方指定还是库自动分配？（设计倾向库自动分配，LayoutSpec 不暴露 ID。）
- BMP/TIFF/EMF/WMF 的尺寸字段在不同生成器是否一致？实现前用样本核对。
- 背景图片是否需要支持 `a:fillRect` 之外的 tile 模式？首版只做 stretch，tile 显式 `ErrUnsupportedEdit`。
