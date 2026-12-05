## Why

折线叠加层已支持次坐标轴；面积叠加层同样需要。复用现有次轴机制即可补齐面积次轴。

## What Changes

- `ChartSpec` / `ChartData` 追加 `AreaSecondaryAxis bool`；仅 bar+area 时有效。
- areaChart 使用第二组 axId；次类别轴/次值轴与 line 次轴共用。
- 解析按 plot axId 推断 Line/Area 次轴。
- 失败零残留。

本变更 **不包含** 面积次轴独立样式/标题、多线多轴、其他组合、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-area-secondary-axis`: 面积叠加层次坐标轴。

## Impact

- 公共 API：`ChartSpec.AreaSecondaryAxis` / `ChartData.AreaSecondaryAxis` 字段。
- 内部：`internal/chart/build/parse`。
- 文档：ADR-056、README、CHANGELOG、兼容矩阵。
- 风险：line/area 同时次轴时共用同一组次轴。
