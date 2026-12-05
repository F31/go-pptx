## Why

次坐标轴已支持数据叠加，但无法给次值轴加标题；双轴图缺少语义区分。

## What Changes

- `ChartAxisOptions` 追加 `SecondaryValueTitle` / `SecondaryValueTitleRotation`。
- 次值轴写独立 `c:title`，复用现有字号/字体族。
- parse 回读次值轴标题与旋转。
- 标题非空但无次坐标轴时拒绝。

不包含：次类别轴标题、次值轴独立字号/字体族。

## Capabilities

### New Capabilities

- `chart-secondary-title`：次值轴标题。

## Impact

- 公共 API：`ChartAxisOptions` 追加字段。
- 内部：`internal/chart/{types,build,parse,frag}.go`。
- 文档：ADR-068、CHANGELOG、兼容矩阵。
- 风险：客户端可能隐藏次轴标题。
