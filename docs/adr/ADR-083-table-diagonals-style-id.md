# ADR-083: 表格对角线边框与内置样式引用

## 状态

已接受（2026-12-05，v2.4.2 开发中）。

## 决策

1. `CellBordersSpec` 追加 `TlToBr` / `BlToTr`，分别写 `a:lnTlToBr` / `a:lnBlToTr`。
2. `TableSpec.StyleID` 写入 `a:tblPr/a:tableStyleId`（标准子元素写法），值为含花括号 GUID。
3. `StyleID` 非空时校验 `{8-4-4-4-12}` 十六进制格式；非法返回 `ErrInvalidArgument`。
4. 读侧 `TableShape.StyleID()` 优先读标准子元素，回退旧样本的 `tableStyleId` 属性。
5. `EffectiveCellStyle.Borders` 追加 `TlToBr` / `BlToTr`；样式库 `tl2br` / `tr2bl` 映射到对应字段。
6. 不内置样式 GUID 常量，避免未验证映射；调用方传 PowerPoint 样式 GUID。

## 后果

- 正向：创建表格可带对角线，并可引用 PowerPoint 内置表格样式。
- 限制：不解析/渲染内置样式矩阵；仅引用 ID，客户端负责解析。
- 验证：单元测试 + 13 页 L3；PowerPoint/WPS 重存保留 styleId 与对角线。
