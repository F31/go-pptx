## Why

轴标题已支持字号/字体族，但值轴标题通常需要 -90° 竖排；需要可独立控制的类别/值轴旋转。

## What Changes

- `ChartAxisOptions` 追加 `CategoryTitleRotation` / `ValueTitleRotation`（度，-90..90）。
- 轴标题 `a:bodyPr@rot` 写 1/60000 度；解析回读。
- 越界返回 `ErrInvalidArgument`。

不包含：任意富文本、类别/值轴独立字号/字体族。

## Capabilities

### New Capabilities

- `chart-axis-title-rotation`：类别/值轴标题旋转。

## Impact

- 公共 API：`ChartAxisOptions` 追加字段。
- 内部：`internal/chart/{types,build,parse,frag}.go`。
- 文档：ADR-066、CHANGELOG、兼容矩阵。
- 风险：客户端可能忽略不支持的旋转。
