## Why

v2.4 的 `AddCustomShape` 只支持 move/line/bezier/close；真实 custGeom 还常用 `arcTo` 与 `gdLst` 公式。补齐这两项即可覆盖常见图标/弧形轮廓，且仍复用现有路径 DTO。

## What Changes

- 扩展 `PathCommand`：`WR/HR/StartAngle/SwingAngle`，读写 `a:arcTo` 属性。
- `CustomShapeSpec` 新增 `Guides []GeomGuide`，写 `a:custGeom/a:gdLst`；新增 `MaxCustomGuides` 预算。
- `buildCustGeom` 支持 arcTo 与 guides 校验；读侧 `Geometry()` 回读。
- 失败零残留。

本变更 **不包含** 公式求值/约束求解、路径布尔运算、freeform 手势、图表/OLE。

## Capabilities

### New Capabilities

- `custom-geometry-advanced`: arcTo 与 guide 公式写入。

## Impact

- 公共 API：`CustomShapeSpec.Guides`、`PathCommand` 字段、`MaxCustomGuides`、capability/API 金样。
- 内部：`internal/document/geometry` 解析 arcTo 属性；根包编码复用 `buildCustGeom`。
- 文档：ADR-042、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：不校验公式语义；客户端对非法公式可能忽略或修复。
