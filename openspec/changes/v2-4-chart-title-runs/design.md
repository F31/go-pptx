## Context

主标题与轴标题共用 c:title/c:tx/c:rich 结构；run 构建器已存在。

## Decisions

1. `TitleRuns` 非空时优先于 `Title`。
2. 复用 `buildAxisTitle` 与 `validateChartTitleRuns`。
3. parse 主标题 runs；Title 保持 NodeText 拼接。
4. Canonical 复用 CanonicalTitleSubtree。
5. 不做超链接/渐变/段落属性。

## Non-goals

标题超链接、渐变文字、阴影/发光、独立段落属性。
