## Why

图例位置已可配置；逐系列隐藏图例是报表常见需求，且只追加 `c:legendEntry`。

## What Changes

- `ChartSpec` / `ChartData` 追加 `LegendHiddenSeries []int`。
- 构建 legend 时为每个索引写 `<c:legendEntry><c:idx .../><c:delete val="1"/></c:legendEntry>`。
- 解析/Canonical 支持 legendEntry；负数索引拒绝。
- 失败零残留。

本变更 **不包含** 图例字体/边框/布局、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-legend-entries`: 逐系列隐藏图例。

## Impact

- 公共 API：`LegendHiddenSeries` 字段。
- 内部：`internal/chart/build/parse/canonical`。
- 文档：ADR-061、CHANGELOG、兼容矩阵。
- 风险：索引需与系列顺序一致；越界索引由客户端忽略。
