## Context

legend txPr/defRPr 已可写字号；字体族只需追加 a:latin。

## Decisions

1. `LegendFontFamily` 非空时写 `a:latin typeface`，即使 fontSize=0 也写 txPr。
2. parse 读 defRPr/a:latin@typeface。
3. CanonicalLegendTxPr 允许 defRPr 下的 latin。
4. 控制字符/XML 非法值拒绝。
5. 不做 ea/cs 字体/边框/布局。

## Non-goals

图例边框/布局、ea/cs 字体、OLE/SmartArt。
