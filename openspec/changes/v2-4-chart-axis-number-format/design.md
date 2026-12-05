## Context

`c:numFmt` 位于轴标题之后，用 formatCode 表达 Excel 风格格式。

## Decisions

1. 空格式不写节点。
2. sourceLinked 固定 0。
3. 次值轴空时沿用主值轴。
4. 散点/气泡 X 轴复用类别格式。
5. 非空格式不得超过 255 字符或含控制字符。

## Non-goals

sourceLinked=1、本地化格式解析、逐标签格式。
