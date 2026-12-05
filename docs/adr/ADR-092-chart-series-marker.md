# ADR-092: 图表系列标记

## 状态

已接受（2026-12-05，v2.4.3 开发中）。

## 决策

1. 新增 `ChartMarker`，并在 `ChartSeries` 上追加 `Marker *ChartMarker`。
2. 写 `c:ser/c:marker`：`symbol`、`size`、`spPr`（solidFill/ln）。
3. symbol 支持 circle/square/diamond/triangle/x/star/dot/plus/dash/none/auto；空默认 circle。
4. size 0 省略，否则 2..72；颜色复用 `ChartColor`。
5. 仅 line/scatter/bubble 系列写/读 marker；bar/area 系列拒绝。
6. canonical 允许 marker，并校验 symbol/size/spPr 子集。

## 后果

- 正向：折线/散点/气泡可按系列配置标记。
- 限制：不支持 3D 标记、渐变/图片标记、复杂线型。
