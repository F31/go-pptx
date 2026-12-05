# ADR-056: 面积叠加层次坐标轴

## 状态

已接受（2026-12-04，v2.4 第二十批）。

## 背景

line overlay 已支持次轴；area overlay 也可复用同一组次轴。

## 决策

1. `ChartSpec/ChartData.AreaSecondaryAxis`；仅 bar+area 有效。
2. areaChart 使用 catAxID+2 / valAxID+2；任一 secondary 标志为 true 时写次轴。
3. line 与 area 同时次轴时共用同一组次轴。
4. Parse 比较 bar 与 line/area 的首个 axId 推断各自次轴。
5. 不做独立面积次轴样式/标题/多轴。

## 后果

- 正向：面积次轴可用；纯字段追加。
- 限制：line/area 同时次轴共享次轴；客户端可能重排轴。
- 验证：单元往返/Canonical；PowerPoint/WPS/LibreOffice 重存保留 2 catAx/2 valAx。
