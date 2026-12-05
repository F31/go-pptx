## ADDED Requirements

### Requirement: Bubble charts can be created and read
库 SHALL 支持 `ChartBubble` 与 `ChartSeries.BubbleSizes`，构建 `c:bubbleChart` + `c:xVal`/`c:yVal`/`c:bubbleSize` + 两个 `c:valAx`。解析/Canonical/SetData SHALL 识别气泡图，XValues/BubbleSizes 与 Values 等长，类别可空。

#### Scenario: Bubble round-trip
- **WHEN** AddChart 创建含 X/Y/size 的气泡图并读回
- **THEN** XML 含 `c:bubbleChart`、`c:bubbleSize`、两个 valAx
- **AND** `Data().Type == ChartBubble` 且 BubbleSizes 保真

#### Scenario: Length mismatch rejected
- **WHEN** BubbleSizes 与 Values 长度不同
- **THEN** 返回 `ErrInvalidArgument` 且不创建 chart Part
