## Context

`GroupShape.Children()` 已能读取 `p:grpSp` 子形状；`shapeXfrmOf`/`worldAffine` 已能计算顶层与组内几何。当前缺的是把既有顶层形状移入组的写侧。

## Goals / Non-Goals

**Goals:**

- `AddGroup` 按 ID 组合顶层形状，保留原始子元素字节与 z-order。
- `Ungroup` 把子形状还原到组所在位置。
- 组矩阵使用 `chOff/chExt = off/ext`，使子坐标即页面坐标，避免重算每个子形状。
- 失败零残留、一次 revision。

**Non-Goals:**

- 不做连接符/freeform 写侧、嵌套组专用 API、组样式编辑。
- 不重写子形状坐标或旋转；组包围盒按世界 AABB 计算。

## Decisions

### 1. 组片段由原始子元素字节拼装

`AddGroup` 在 spTree 中按文档序选出目标元素，计算并集 AABB；用 `doc.Slice(child.Source)` 原样嵌入新 `p:grpSp`。首个目标位置替换为组片段，其余目标删除。这样保留子元素字节，不产生第二套形状写路径。

### 2. 组变换用恒等映射

新组 `a:xfrm` 写 `off/ext` 为并集 AABB，`chOff/chExt` 与 `off/ext` 相同；子形状坐标无需改写。组 `cNvPr@id` 由现有 `allocShapeID` 分配。

### 3. Ungroup 用子元素字节替换组元素

`GroupShape.Ungroup` 按组内文档序拼装非簿记子元素原始字节，替换整个 `p:grpSp`，保持 z-order 与形状 ID。组句柄随后失效。

### 4. 失败边界

重复 ID、找不到、无形状、包围盒宽高 ≤0 返回 `ErrInvalidArgument`/`ErrNotFound`；所有校验在 staging 前完成，失败 revision 不变。
