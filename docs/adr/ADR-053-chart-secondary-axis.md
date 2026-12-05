# ADR-053: 柱+线次坐标轴

## 状态

已接受（2026-12-04，v2.4 第十七批）。

## 背景

柱+线组合已共享主轴；双量纲报表需要折线使用次坐标轴。

## 决策

1. `ChartSpec/ChartData.SecondaryAxis`；仅 bar+line 且 LineSeries 非空有效。
2. 次轴 ID 固定为 catAxID+2 / valAxID+2。
3. lineChart 使用次 axId；plotArea 增加隐藏次类别轴（delete=1）与右侧次值轴（axPos=r）。
4. Parse 以 valAx 数量==2 推断 SecondaryAxis。
5. Canonical 允许 1/1 共享轴或 2/2 次轴；所有 valAx/catAx 扩展仍走白名单。
6. 不做次轴独立样式/标题/多线多轴。

## 后果

- 正向：双量纲柱+线可用；纯字段追加。
- 限制：次轴固定右侧/隐藏类别轴；客户端可能重排轴。
- 验证：单元往返/Canonical；PowerPoint/WPS/LibreOffice 重存保留 2 catAx/2 valAx。
