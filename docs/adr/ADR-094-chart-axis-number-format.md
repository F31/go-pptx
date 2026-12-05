# ADR-094: 图表轴数字格式

## 状态

已接受（2026-12-05，v2.4.3 开发中）。

## 决策

1. `ChartAxisOptions` 追加 `ValueNumberFormat` / `CategoryNumberFormat` / `SecondaryValueNumberFormat`。
2. 写 `c:numFmt formatCode="..." sourceLinked="0"`，位于标题之后。
3. 值轴用 `ValueNumberFormat`；类别轴用 `CategoryNumberFormat`；散点/气泡 X 轴复用 `CategoryNumberFormat`。
4. 次值轴可用 `SecondaryValueNumberFormat` 覆盖，空则沿用主值轴。
5. 校验长度 ≤255 且无控制字符。
6. canonical 接受 `numFmt`，要求非空 formatCode 且无子元素。

## 后果

- 正向：百分比、千分位、货币等格式可显式指定。
- 限制：不建模 `sourceLinked=1`、逐轴字体级格式。
