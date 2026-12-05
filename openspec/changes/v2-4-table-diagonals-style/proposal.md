## Why

表格创建侧缺对角线边框和内置样式引用，复杂表格只能退化为四边框。

## What Changes

- `CellBordersSpec` 追加 `TlToBr` / `BlToTr`。
- `TableSpec.StyleID` 写 `a:tblPr/a:tableStyleId`。
- 读侧支持标准子元素，并回退旧属性写法。
- `EffectiveCellStyle.Borders` 暴露两条对角线。

不包含：内置样式矩阵解析、主题线引用、两侧样式冲突合并。

## Capabilities

### New Capabilities

- `table-diagonals-style`: 表格对角线边框与内置样式 ID 引用。

## Impact

- 公共 API：新增字段，方法/类型计数不变。
- 文档：ADR-083、CHANGELOG、兼容矩阵。
