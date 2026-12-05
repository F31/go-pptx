## Why

次值轴标题已支持，但次类别轴仍只能隐藏；双轴图需要显式次级类别标签时无法表达。

## What Changes

- `ChartAxisOptions` 追加 `SecondaryCategoryTitle` / `SecondaryCategoryTitleRotation`。
- 非空标题时次 catAx 由 delete=1 改为 delete=0，并写 `c:title`。
- parse 回读第二个 catAx/dateAx 标题。
- 复用共享字号/字体族；无次轴时拒绝标题。

不包含：次类别轴刻度/标签格式、与主轴完全独立的字体族。

## Capabilities

### New Capabilities

- `chart-secondary-category-title`: 次类别轴标题。

## Impact

- 公共 API：`ChartAxisOptions` 追加 2 个字段。
- 内部：`internal/chart/{types,build,parse,frag}.go`。
- 文档：ADR-079、CHANGELOG、兼容矩阵。
- 风险：显示次级类别标签可能与主轴重叠。
