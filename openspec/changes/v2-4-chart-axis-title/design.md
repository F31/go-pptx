## Context

catAx/dateAx/valAx 已由 `BuildCatOrDateAxFragment` / `BuildValAxFragment` 生成；轴标题是 `c:title` 富文本子树。

## Decisions

1. `CategoryTitle` 用于 catAx/dateAx；散点/气泡第一个 valAx（X）复用它。
2. `ValueTitle` 用于 valAx；散点/气泡第二个 valAx（Y）。
3. title 放在 axPos 之后；使用现有 `CanonicalTitleSubtree`。
4. 轴标题纯文本，写 `a:bodyPr/lstStyle/p/r/rPr/t`，overlay=0。
5. 次坐标轴不单独建模标题，避免重复。
6. 空标题不写 title。

## Non-goals

轴标题字体/旋转/富文本、次坐标轴独立标题、轴单位/刻度。
