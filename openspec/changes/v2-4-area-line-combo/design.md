## Context

组合图由 plotArea 下多个图表组共享/分轴表达；现有代码已有 bar+line 与次轴处理。

## Decisions

1. area 主图后用 lineChart 写折线层。
2. 次轴沿用 catAx+2/valAx+2。
3. 读侧按 area 图 axId 与 line 图 axId 是否相同设置 SecondaryAxis。
4. canonical 增加 area+line 分支。

## Non-goals

scatter+line、area+bar、多轴扩展、组合图独立数据标签。
