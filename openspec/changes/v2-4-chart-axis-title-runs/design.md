## Context

轴标题已是 `c:title/c:tx/c:rich/a:p`；只需在 `a:p` 内写多个 `a:r`。

## Decisions

1. `ChartTitleRun` 支持 Text、Bold、Italic、Size、FontFamily、Color。
2. Runs 非空时优先于纯 Text；每 run 写 `a:r/a:rPr/a:t`。
3. Color 只支持 RRGGBB；Size 0..400；字体族 XML 转义。
4. parse 在 >1 run 或任一非默认格式时回填 Runs；否则保持纯文本。
5. CanonicalRichText 允许 rPr 下 solidFill/srgbClr。
6. 不做下划线/删除线/超链接/主题色。

## Non-goals

下划线、删除线、超链接、主题色、复杂段落属性。
