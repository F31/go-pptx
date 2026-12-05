## Why

图表轴无法指定数字格式，百分比/千分位只能依赖客户端默认。

## What Changes

- `ChartAxisOptions` 追加值轴/类别轴/次值轴格式码。
- 写/读 `c:numFmt`。
- 校验长度与控制字符；canonical 接受 numFmt。

不包含：sourceLinked=1、逐标签格式。

## Capabilities

### New Capabilities

- `chart-axis-number-format`: 图表轴数字格式。

## Impact

- 公共 API：新增 3 个字段，无新增类型。
- 文档：ADR-094、CHANGELOG、兼容矩阵。
