## Context

v2.3 的 `Shape`/`TextRun` 已有稳定的 XML 定位与 `editplan` 提交；关系流写入有 `relsXML`/`nextRID`/`insertRel` 与 `relsPlanOp`。当前 `shapeNode` 已能读写 `p:cNvPr` 的 alt text，文本 Run 有 `a:rPr` 增量 patch，适合追加超链接与 custGeom。

## Goals / Non-Goals

**Goals:**

- 超链接和自定义几何都只走现有单事务写路径。
- 外部 URL 先做协议白名单，内部跳转先解析到真实 slide Part。
- 复用 `GeomPath`/`PathCommand`，不新建第二套几何 DTO。
- 形状/文本链接可读回，行为与写入一致。

**Non-Goals:**

- 不做分组、连接符、freeform 手势编辑、图表类型扩展、OLE、SmartArt。
- 不做超链接点击动画、动作按钮、外部文件打开动作。
- 不写 `a:custGeom` 的 arcTo/公式 guide 全集；只支持 v2.4 需要的命令子集。

## Decisions

### 1. `LinkSpec` 用 URL / SlideID 二选一

`LinkSpec{URL, SlideID, Tooltip}`：`URL` 非空时写外部关系，`SlideID` 非零时写内部 slide 关系，两者同时出现或都为空返回 `ErrInvalidArgument`。URL 只允许 `http`/`https`/`mailto`/`tel`，其余协议返回 `ErrUnsupportedEdit`。

### 2. 形状链接在 `p:cNvPr`，文本链接在 `a:rPr`

形状 `a:hlinkClick` 插在 `p:cNvPr` 内；文本 `a:hlinkClick` 插在 `a:rPr` 内。两者都通过 `r:id` 引用 slide rels；内部跳转额外写 `action="ppaction://hlinksldjump"`。已有同目标关系复用，否则分配 `rIdN` 并一次性 patch rels。

### 3. 自定义几何复用现有读侧 DTO

`CustomShapeSpec{Paths []GeomPath}` 直接复用 `GeomPath`/`PathCommand`/`Point`。写入只接受 `moveTo`/`lnTo`/`cubicBezTo`/`quadBezTo`/`close`，点数和路径数做上限校验；`arcTo` 等返回 `ErrUnsupportedEdit`。路径 `w/h` 取 `GeomPath.Width/Height`，为零时回退形状宽高。

### 4. 校验与预算

- 超链接：拒绝空、控制字符、非法 scheme；tooltip 做 XML 转义。
- 自定义几何：`MaxCustomPaths = 256`、`MaxCustomPathCommands = 4096`；无路径或点数为负/越界返回 `ErrInvalidArgument` 或 `ErrLimitExceeded`。
- 所有校验在 staging 前完成；rels 与形状 patch 同一 `MultiPartPlan`。
