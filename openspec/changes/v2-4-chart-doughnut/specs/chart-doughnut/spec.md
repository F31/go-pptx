## ADDED Requirements

### Requirement: Doughnut charts can be created and read
库 SHALL 支持 `ChartDoughnut`，构建 `<c:doughnutChart>`（`varyColors=1`、`firstSliceAng=0`、`holeSize=50`），不写轴。解析/Canonical/SetData SHALL 识别 `doughnutChart`；误差线/趋势线与饼图一样拒绝。

#### Scenario: Doughnut round-trip
- **WHEN** AddChart 创建圆环图并读回 ChartData
- **THEN** chart XML 含 `c:doughnutChart` 与 `c:holeSize`
- **AND** `Data().Type == ChartDoughnut` 且无 `c:axId`

#### Scenario: Doughnut rejects axes-specific options
- **WHEN** 圆环图 series 带 trendline/error bars
- **THEN** 返回 `ErrInvalidArgument` 且不创建 chart Part
