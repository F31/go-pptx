## Context

`c:legend` 是 chart 子元素；当前 build/parse/canonical 都未处理。

## Decisions

1. `LegendPosition` 白名单 b/tr/l/r/t；空不写 legend。
2. build 在 plotArea 后写 `<c:legend><c:legendPos val="..."/><c:overlay val="0"/></c:legend>`。
3. parse 读 `c:legend/c:legendPos@val`。
4. Canonical 允许最多一个 legend，子元素仅 legendPos/overlay；legendPos 值白名单。
5. 不做图例字体/边框/逐系列开关。

## Non-goals

图例字体/边框/逐系列开关、OLE/SmartArt。
