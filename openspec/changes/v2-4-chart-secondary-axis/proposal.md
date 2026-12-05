## Why

柱+线组合图已共享主轴；实际报表常需给折线叠加次坐标轴。为组合图补上次坐标轴即可覆盖双量纲场景。

## What Changes

- `ChartSpec` / `ChartData` 追加 `SecondaryAxis bool`；仅 `LineSeries` 非空且主类型 `ChartBar` 时有效。
- 构建：lineChart 使用第二组 axId，plotArea 增加隐藏次类别轴 + 右侧次值轴。
- 解析/Canonical/SetData 识别 4 轴组合。
- 失败零残留。

本变更 **不包含** 次坐标轴独立样式/标题、多线多轴、其他组合图、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-secondary-axis`: 柱+线次坐标轴。

## Impact

- 公共 API：`ChartSpec.SecondaryAxis` / `ChartData.SecondaryAxis` 字段。
- 内部：`internal/chart/build/parse/canonical/frag`。
- 文档：ADR-053、README、CHANGELOG、兼容矩阵。
- 风险：次轴位置固定右侧，隐藏类别轴 delete=1；客户端可能重排轴。
