# ADR-046: 散点图

## 状态

已接受（2026-12-04，v2.4 第十批）。

## 背景

散点图使用数值 X/Y 两轴，和分类图的数据/轴模型不同，但可复用 series/工作簿/ChartShape 管线。

## 决策

1. 追加 `ChartScatter`；`ChartSeries.XValues []float64`。
2. 散点图要求 `len(XValues)==len(Values)`，Categories 可空；非散点忽略 XValues。
3. 构建 `scatterStyle=lineMarker`、`xVal`/`yVal` numRef，使用两个 `valAx`（catAxID 作 X 轴、valAxID 作 Y 轴）。
4. 工作簿 A 列：首系列有 XValues 时写数值 X，否则保持 Categories 字符串。
5. Parse 从 xVal/yVal 读；Canonical 对 scatter 要求两个 valAx、无 catAx/dateAx，系列允许 xVal/yVal。
6. 不做气泡图、组合图、3D 散点、平滑线配置。

## 后果

- 正向：散点图可用，读写/SetData 兼容；XValues 为追加字段。
- 限制：散点轴标签/刻度由客户端决定；不支持气泡第三维。
- 验证：单元往返/长度错误；PowerPoint/WPS/LibreOffice 重存保留 scatterChart/xVal/yVal。
