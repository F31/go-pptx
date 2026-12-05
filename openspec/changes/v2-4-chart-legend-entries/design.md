## Context

`c:legend` 已支持位置；`c:legendEntry` 可按 series idx 删除图例项。

## Decisions

1. `LegendHiddenSeries []int`；仅非负索引。
2. build 在 legendPos 后写 legendEntry（idx+delete=1），再写 overlay。
3. parse 收集 delete=1 的 legendEntry idx。
4. CanonicalLegend 允许 legendEntry，校验 idx 为整数、delete 存在。
5. 不做字体/边框/布局。

## Non-goals

图例字体/边框/布局、OLE/SmartArt。
