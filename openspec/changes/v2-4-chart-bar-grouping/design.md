## Context

`c:barChart/c:grouping@val` 已存在；当前 build 固定 clustered，parse 忽略。

## Decisions

1. `BarGrouping` 允许空（默认 clustered）、clustered、stacked、percentStacked。
2. 仅 ChartBar / ChartBar3D 可设置；其他类型非空报错。
3. build 写 grouping；parse 读回（空保留默认）。
4. Canonical 不改 grouping 值白名单，只保留现有元素白名单。
5. 不做面积/折线堆叠、次轴堆叠。

## Non-goals

面积/折线堆叠、次轴堆叠、OLE/SmartArt。
