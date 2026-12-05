# ADR-044: 面积图与雷达图

## 状态

已接受（2026-12-04，v2.4 第八批）。

## 背景

圆环图落地后，面积/雷达仍缺失；两者与折线共用 categories+series+axes，适合补齐。

## 决策

1. 在 `ChartDoughnut` 后追加 `ChartArea`、`ChartRadar`，保持既有 iota 值不变。
2. `String` = area/radar；`PlotElement` = areaChart/radarChart。
3. 面积图：`grouping=standard`、`varyColors=0`、series、cat/val 轴。
4. 雷达图：`radarStyle=marker`、`varyColors=0`、series、cat/val 轴。
5. Canonical/校验把两类与 bar/line 同组（要求 1 个 cat/date 轴 + 1 个 val 轴）；允许现有轴扩展。
6. 不做组合图、堆叠/百分比、填充样式配置、3D/散点/气泡。

## 后果

- 正向：第六/第七类图表可用，读写/SetData 兼容。
- 限制：样式固定；客户端可能按主题调整。
- 验证：单元测试 + PowerPoint/WPS/LibreOffice 重存保留 areaChart/radarChart。
