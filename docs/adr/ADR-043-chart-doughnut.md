# ADR-043: 圆环图（ChartDoughnut）

## 状态

已接受（2026-12-04，v2.4 第七批）。

## 背景

受限图表长期只有柱/折/饼。圆环图数据模型与饼图相同，只差 plot 元素与 `holeSize`，是补齐占比类报表的最低成本选项。

## 决策

1. 在 `ChartPie` 后追加 `ChartDoughnut`，保持既有 iota 值不变。
2. `String()="doughnut"`、`PlotElement()="doughnutChart"`；`ChartTypeFromPlot` 反向识别。
3. 构建复用 `writeSer`，写 `<c:doughnutChart><c:varyColors val="1"/>...<c:firstSliceAng val="0"/><c:holeSize val="50"/></c:doughnutChart>`，不写轴。
4. 校验与饼图同组：拒绝 error bars/trendline；Canonical 允许 varyColors/firstSliceAng/holeSize/dLbls，无轴。
5. holeSize 固定 50，不新增字段；后续需要再追加 ChartSpec 字段。

## Non-goals

面积图/雷达图/组合图、每图表 holeSize、OLE/SmartArt。

## 后果

- 正向：第四类图表可用，读写/SetData 兼容；常量追加不破坏既有值。
- 限制：圆环内径固定 50；客户端可能按主题调整样式。
- 验证：单元测试 + PowerPoint/WPS/LibreOffice 重存保留 doughnutChart/holeSize。
