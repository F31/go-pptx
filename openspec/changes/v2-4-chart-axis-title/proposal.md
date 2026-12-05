## Why

图表已有轴位置/对数/极值/日期轴，但缺少轴标题；这是图表可读性最直接的缺口。

## What Changes

- `ChartAxisOptions` 追加 `CategoryTitle` / `ValueTitle`。
- catAx/dateAx 写 `c:title`；valAx 写 `c:title`；散点/气泡 X 轴复用 `CategoryTitle`。
- parse 读回轴标题；Canonical 校验 title 子树。
- 控制字符/非法 XML 返回 `ErrInvalidArgument`。

不包含：轴标题字体/旋转/富文本、次坐标轴独立标题。

## Capabilities

### New Capabilities

- `chart-axis-title`：类别轴/值轴标题。

## Impact

- 公共 API：`ChartAxisOptions` 追加字段。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`。
- 文档：ADR-064、CHANGELOG、兼容矩阵。
- 风险：客户端可能按主题字体渲染。
