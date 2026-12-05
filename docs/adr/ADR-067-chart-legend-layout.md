# ADR-067: 图例手工布局

## 状态

已接受（2026-12-05，v2.4 第三十一批）。

## 决策

1. 新增 `ChartLegendLayout`，X/Y/Width/Height 归一化 0..1。
2. `ChartSpec` / `ChartData` 以指针追加 `LegendLayout`；nil=自动。
3. 写 `c:layout/c:manualLayout`，layoutTarget=inner，四 Mode=factor。
4. 指针非 nil 时要求 Width/Height>0，四值均 ≤1。
5. parse 仅在 x/y/w/h 都可解析时回填。
6. Canonical 允许 layout/manualLayout 白名单，Mode 必须 factor。
7. 与 legendPos 共存；不做自动避让/边框/像素单位。

## 后果

- 正向：图例可精确放置并往返；type 计数 206→207。
- 限制：客户端可能按自身规则调整；不支持 outer/自动避让。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 x/w。
