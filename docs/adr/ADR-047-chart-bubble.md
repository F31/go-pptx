# ADR-047: 气泡图

## 状态

已接受（2026-12-04，v2.4 第十一批）。

## 背景

散点图已有数值 X/Y；气泡图增加大小维度，是自然扩展，复用双 valAx 与工作簿管线。

## 决策

1. 追加 `ChartBubble` 与 `ChartSeries.BubbleSizes`。
2. 气泡图要求 XValues/BubbleSizes 与 Values 等长；Categories 可空。
3. 构建 `bubbleChart`（varyColors=0、bubbleScale=100、showNegBubbles=0）+ `xVal`/`yVal`/`bubbleSize` + 两个 valAx。
4. 工作簿仍只写 X/Y；BubbleSizes 仅存 chart cache（首版限制）。
5. Parse/Canonical/SetData 接受 bubbleChart；Canonical 系列允许 bubbleSize，轴要求两个 valAx。
6. 不做 3D 气泡/组合图/大小轴配置。

## 后果

- 正向：气泡图可用，纯追加字段/常量。
- 限制：工作簿无独立 bubble size 列；客户端可能按主题调整气泡缩放。
- 验证：单元往返/长度错误；PowerPoint/WPS/LibreOffice 重存保留 bubbleChart/bubbleSize。
