# ADR-093: 图表轴网格线

## 状态

已接受（2026-12-05，v2.4.3 开发中）。

## 决策

1. 新增 `ChartGridlines`，并在 `ChartAxisOptions` 追加主/次网格线字段。
2. 写 `c:majorGridlines` / `c:minorGridlines`，内部 `c:spPr/a:ln`。
3. 支持线宽、sRGB/主题色、`NoLine`；空对象写空网格线节点使用客户端默认。
4. `ValueMajor/Minor` 作用于值轴；散点/气泡的 X/Y 值轴都会使用。
5. `CategoryMajor/Minor` 作用于类别轴。
6. 次值轴不重复写 value gridlines，避免双份网格线。
7. canonical 接受并校验 gridlines 子集。

## 后果

- 正向：图表网格线可显式控制样式/隐藏。
- 限制：仅主/次网格线，无逐轴独立次轴网格线。
