# ADR-080: 主图表标题富文本

## 状态

已接受（2026-12-05，v2.4 第四十四批）。

## 决策

1. `ChartSpec/ChartData.TitleRuns` 非空时优先于 `Title`。
2. 复用 `buildAxisTitle`、`validateChartTitleRuns` 与 CanonicalTitleSubtree。
3. parse 主标题 runs；`Title` 保持 NodeText 拼接。
4. 不做标题超链接、渐变文字、阴影/发光、段落属性。

## 后果

- 正向：主标题支持与轴标题相同的 run 样式。
- 限制：客户端可能重写为单 run。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 Combo 与红色粗体。
