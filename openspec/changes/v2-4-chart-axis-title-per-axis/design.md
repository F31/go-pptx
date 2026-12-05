## Context

共享字号/字体族已写入每个轴标题；只需在构建时按轴解析覆盖值。

## Decisions

1. `CategoryTitleFontSize` / `ValueTitleFontSize` / `SecondaryValueTitleFontSize`：0 回退共享。
2. `CategoryTitleFontFamily` / `ValueTitleFontFamily` / `SecondaryValueTitleFontFamily`：空回退共享。
3. 每轴只写最终解析值，不重复共享字段。
4. parse 各轴独立回读；共享字段保留首个/回退值以兼容旧数据。
5. 字号 0..400、字体族 XML 转义校验。

## Non-goals

任意富文本、按轴颜色/粗体/斜体、次类别轴标题。
