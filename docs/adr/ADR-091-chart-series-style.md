# ADR-091: 图表系列纯色填充/线条

## 状态

已接受（2026-12-05，v2.4.3 开发中）。

## 决策

1. 新增 `ChartColor`、`ChartSeriesStyle`，并在 `ChartSeries` 上追加 `Style *ChartSeriesStyle`。
2. 写 `c:ser/c:spPr`：
   - `Fill` → `a:solidFill`；
   - `Line` → `a:ln/a:solidFill`；
   - `LineWidth >0` → `a:ln@w`。
3. 颜色支持 sRGB（RRGGBB）或主题色（accent1 等），二选一。
4. 读侧解析回 `Style`；canonical 接受 `c:spPr` 的 solidFill/ln 子集。
5. 不支持渐变/图案/图片填充、线 dash/cap/join。

## 后果

- 正向：柱/线/面积系列可显式指定纯色，减少对主题默认色的依赖。
- 限制：仅纯色与线宽；复杂线条样式未建模。
