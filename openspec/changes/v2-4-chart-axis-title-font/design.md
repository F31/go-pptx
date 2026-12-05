## Context

轴标题已写 `c:title` 富文本；`a:rPr` 可承载字号与 latin 字体族。

## Decisions

1. `TitleFontSize` ∈ [0,400] pt；0 不写 sz。
2. `TitleFontFamily` 非空时写 `a:rPr/a:latin@typeface`。
3. 格式对类别轴和值轴共用；离群差异以首个标题为准回读。
4. 空标题不写 title，格式字段被忽略。
5. CanonicalRichText 允许 `a:latin`。
6. 非法 XML 控件、字号越界返回 `ErrInvalidArgument`。

## Non-goals

类别/值轴独立格式、旋转、富文本、次坐标轴独立标题。
