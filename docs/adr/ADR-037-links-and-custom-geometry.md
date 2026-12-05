# ADR-037: 超链接与自定义几何写入

## 状态

已接受（2026-12-04，v2.4 第一批）。

## 背景

v2.3 已补齐生成物外观，但形状仍不能写超链接，也不能用 `a:custGeom` 表达非预置路径。`LINK-01` 是 V2.7 P2 的高频缺口，`GEOM-03` 是图片几何裁剪与 pdf2pptx 路径重建的直接依赖。两者都只改形状级 XML 与 slide rels，不需要新 master/OLE/图表类型。

## 决策

1. **`LinkSpec` 二选一**：`URL` 或 `SlideID`，同时提供/都不提供返回 `ErrInvalidArgument`；外部 URL 只允许 http/https/mailto/tel，拒绝 javascript/file/vbscript。
2. **关系复用**：先按 `Type + Target + TargetMode` 查现有 slide rels，命中则复用 `r:id`；否则分配 `rIdN` 并一次 patch。内部跳转写 `opc.RelSlide` + `ppaction://hlinksldjump`，目标用 Part 相对路径。
3. **写入位置**：形状链接写 `p:cNvPr/a:hlinkClick`；文本链接写 `a:rPr/a:hlinkClick`。自闭合父元素在 patch 时展开，保持单事务。
4. **自定义几何复用读侧 DTO**：`CustomShapeSpec.Paths []GeomPath` 直接使用 `PathCommand`/`Point`，只支持 moveTo/lnTo/cubicBezTo/quadBezTo/close；`arcTo` 等显式 `ErrUnsupportedEdit`。
5. **预算**：`MaxCustomPaths = 256`、`MaxCustomPathCommands = 4096`；路径宽高为零时回退形状宽高。
6. **失败零残留**：所有校验在 staging 前完成；形状 patch 与 rels patch 同一 `MultiPartPlan`，拒绝时 revision 不变。

## 后果

- 正向：生成侧可写可点击目录/链接，custGeom 覆盖常见折线/贝塞尔路径；API 纯追加。
- 限制：不做动作按钮、点击动画、外部文件打开动作、arcTo/guide 公式全集、分组/连接符/OLE/图表类型扩展。
- 验证：单元往返 + 零残留；三客户端打开/重存矩阵记录在 `docs/client-compat-matrix-v2.4.md`。
