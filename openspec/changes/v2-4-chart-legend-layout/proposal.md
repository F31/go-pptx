## Why

图例已支持位置/隐藏/字体，但无法精确放置；manualLayout 可让图例避开数据区。

## What Changes

- 新增 `ChartLegendLayout`（X/Y/Width/Height 归一化 0..1）。
- `ChartSpec` / `ChartData` 追加 `LegendLayout *ChartLegendLayout`。
- 写 `c:layout/c:manualLayout`（factor 模式 + x/y/w/h）；解析回读。
- 范围/尺寸校验；Canonical 允许 layout。

不包含：图例边框、自动避让算法、像素单位布局。

## Capabilities

### New Capabilities

- `chart-legend-layout`：图例手工布局。

## Impact

- 公共 API：新增 1 个类型 + 字段；type 计数 206→207。
- 内部：`internal/chart/{types,build,parse,canonical,frag}.go`。
- 文档：ADR-067、CHANGELOG、兼容矩阵、API 计数。
- 风险：客户端可能按自身图例布局覆盖。
