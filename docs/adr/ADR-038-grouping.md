# ADR-038: 顶层形状组合与解散

## 状态

已接受（2026-12-04，v2.4 第二批）。

## 背景

`GroupShape.Children()` 已能读取 `p:grpSp`，但生成侧不能把既有形状组合。模板生成与 pdf2pptx 需要在不重算子坐标的前提下保留形状层级。

## 决策

1. **按 ID 组合顶层形状**：`Slide.AddGroup(GroupSpec)` 接收 `ShapeIDs`，按 spTree 文档序收集目标，重复/不存在 ID 显式报错。
2. **原始子元素字节嵌入**：用 `doc.Slice(child.Source)` 把子元素原字节放入新 `p:grpSp`；首个目标位置替换为组片段，其余目标删除，保留 z-order。
3. **恒等组变换**：组 `off/ext` 为子形状世界 AABB，`chOff/chExt` 与 `off/ext` 相同，因此子坐标无需改写；组 ID 由 `allocShapeID` 分配。
4. **Ungroup 原位还原**：`GroupShape.Ungroup` 用组内非簿记子元素原始字节替换整个组元素，保持 z-order 与 ID。
5. **失败零残留**：所有校验在 staging 前完成；单次 `ApplyPatches` + 单次 revision。组合后子形状旧句柄路径失效属预期。
6. **边界**：不做连接符/freeform、嵌套组专用 API、组样式编辑；零宽高包围盒拒绝。

## 后果

- 正向：生成侧可保留逻辑分组，Ungroup 可逆；子元素字节保真。
- 限制：组矩阵在客户端重存时可能被规范化；旋转子形状的包围盒按世界 AABB 计算。
- 验证：单元往返/零残留；PowerPoint/WPS/LibreOffice 见 `docs/client-compat-matrix-v2.4.md`。
