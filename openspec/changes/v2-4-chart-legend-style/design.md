## Context

legend 已支持 pos/entry；txPr 可设置字号，overlay 控制覆盖绘图区。

## Decisions

1. `LegendFontSize` 1..400 pt；0 不写 txPr。
2. build 在 overlay 后写 `txPr/bodyPr/lstStyle/p/pPr/defRPr@sz` 与 endParaRPr。
3. `LegendOverlay` 写 overlay val=1/0；默认 0。
4. parse 读 defRPr@sz/overlay；CanonicalLegend 增加 txPr 白名单校验。
5. 不做边框/布局/字体族。

## Non-goals

图例边框/布局/字体族、OLE/SmartArt。
