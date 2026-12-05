## Context

`a:tcPr` 支持 `lnTlToBr` / `lnBlToTr`；表格样式标准写法是 `a:tblPr/a:tableStyleId` 子元素。

## Decisions

1. 对角线复用 `BorderSpec` 与 `borderLineXML`。
2. `StyleID` 只接受含花括号 GUID，避免写入非法 `ST_Guid`。
3. 读侧优先子元素，属性仅兼容旧样本。
4. `EffectiveCellStyle` 对角线读取映射样式库 `tl2br`/`tr2bl`。
5. 不提供内置样式常量。

## Non-goals

样式矩阵求值、主题线引用、样式冲突自动合并、内置样式名称表。
