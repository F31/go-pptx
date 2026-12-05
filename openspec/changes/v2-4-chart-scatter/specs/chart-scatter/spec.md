## ADDED Requirements

### Requirement: Scatter charts can be created and read
库 SHALL 支持 `ChartScatter` 与 `ChartSeries.XValues`，构建 `c:scatterChart` + `c:xVal`/`c:yVal` + 两个 `c:valAx`。解析/Canonical/SetData SHALL 识别散点，XValues 与 Values 等长，类别可空。

#### Scenario: Scatter round-trip
- **WHEN** AddChart 创建含 X/Y 数值的散点图并读回
- **THEN** XML 含 `c:scatterChart`、`c:xVal`、`c:yVal`、两个 `c:valAx`
- **AND** `Data().Type == ChartScatter` 且 XValues/Values 保真

#### Scenario: Length mismatch rejected
- **WHEN** XValues 与 Values 长度不同
- **THEN** 返回 `ErrInvalidArgument` 且不创建 chart Part
