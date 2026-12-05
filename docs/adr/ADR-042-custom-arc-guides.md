# ADR-042: custGeom arcTo 与 guide 公式写入

## 状态

已接受（2026-12-04，v2.4 第六批）。

## 背景

`AddCustomShape` 只支持 move/line/bezier/close；真实 custGeom 常用 `arcTo` 与 `gdLst` 公式。

## 决策

1. 扩展 `PathCommand`：`WR/HR`（EMU）与 `StartAngle/SwingAngle`（1/60000 度）；读写 `a:arcTo`。
2. 读侧缺失属性按 0 保留，不推断；写侧要求 1 个 pt 且 WR/HR > 0。
3. `CustomShapeSpec.Guides []GeomGuide` 写 `<a:gd name fmla>`；名称非空/唯一、公式非空；`MaxCustomGuides=1024`。
4. 不做公式求值/约束求解/布尔运算；非法 XML 字符显式错误。
5. 失败零残留，复用 `buildCustGeom` 事务。

## 后果

- 正向：常见弧形/图标轮廓可写，读回保留 arc/guide 字段。
- 限制：公式语义由客户端决定；不支持路径布尔运算。
- 验证：单元往返/零残留；PowerPoint/WPS/LibreOffice 重存保留 `arcTo` 与 `<a:gd>`。
