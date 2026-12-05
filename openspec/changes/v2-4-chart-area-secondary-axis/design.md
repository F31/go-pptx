## Context

次轴机制已用于 line overlay；area overlay 可复用同一组次轴。

## Decisions

1. `AreaSecondaryAxis` 仅 bar+area 有效。
2. areaChart 使用 catAxID+2 / valAxID+2；`SecondaryAxis || AreaSecondaryAxis` 时写次轴。
3. line 与 area 同时次轴时共用同一组次轴。
4. Parse 通过比较 bar 与 line/area plot 的第一个 axId 推断各自次轴。
5. 不做独立面积次轴样式/标题/多轴。

## Non-goals

面积次轴独立样式/标题、多线多轴、其他组合、OLE/SmartArt。
