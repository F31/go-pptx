## Context

`GeomPath`/`PathCommand` 是读写共用的 custGeom DTO；读侧已识别 `arcTo` 但只保留 pt，未保留 wR/hR/stAng/swAng；写侧显式拒绝 arcTo，`gdLst` 固定为空。

## Decisions

1. `PathCommand` 追加 `WR/HR/StartAngle/SwingAngle`（EMU / 1/60000 度）；不新建第二套命令类型。
2. 读侧解析 `a:arcTo` 的四个属性；缺失按 0 保留，不推断。
3. 写侧 arcTo 要求 1 个 pt 且 WR/HR > 0；属性原样写入。
4. `CustomShapeSpec.Guides []GeomGuide` 写 `<a:gd name="..." fmla="..."/>`；名称非空、公式非空、名称唯一；`MaxCustomGuides=1024`。
5. 不做公式求值；非法公式只做 XML/预算校验，语义由客户端决定。
