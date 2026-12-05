## Context

气泡图与散点图共用 xVal/yVal 与两个 valAx；新增 bubbleSize 数值序列。

## Decisions

1. 追加 `ChartBubble` 与 `ChartSeries.BubbleSizes`。
2. 校验：XValues、BubbleSizes 都与 Values 等长；Categories 可空。
3. 构建 `<c:bubbleChart>` + `varyColors=0`、`bubbleScale=100`、`showNegBubbles=0`，系列写 xVal/yVal/bubbleSize，两个 valAx。
4. 工作簿仍只写 X/Y；BubbleSizes 仅存在 chart cache（首版限制）。
5. Parse 从 bubbleSize 读；Canonical 系列允许 bubbleSize，轴要求两个 valAx。
6. 不做 3D 气泡/组合图/大小轴配置。

## Non-goals

3D 气泡、组合图、气泡大小轴配置、OLE/SmartArt。
