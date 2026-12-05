## Why

散点图已支持数值 X/Y；气泡图只多一个气泡大小维度，是分析类报表的常见扩展，且可复用散点的数值双轴与工作簿管线。

## What Changes

- `ChartType` 追加 `ChartBubble`；String=`bubble`、PlotElement=`bubbleChart`。
- `ChartSeries` 追加 `BubbleSizes []float64`；气泡图要求 XValues/BubbleSizes 与 Values 等长，类别可空。
- 构建 `bubbleChart` + `xVal`/`yVal`/`bubbleSize` + 两个 valAx。
- 解析/Canonical/SetData 接受气泡；Canonical 系列允许 bubbleSize。
- 失败零残留。

本变更 **不包含** 3D 气泡、组合图、气泡大小轴配置、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-bubble`: 气泡图读写。

## Impact

- 公共 API：`ChartBubble` 常量、`ChartSeries.BubbleSizes`。
- 内部：`internal/chart` types/build/parse/canonical。
- 文档：ADR-047、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：默认工作簿只写 X/Y；BubbleSizes 仅存 chart cache，不写独立列。
