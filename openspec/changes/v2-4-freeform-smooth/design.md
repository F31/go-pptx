## Context

Freeform 现在把点写成 lnTo；平滑曲线需要三次贝塞尔，而 `PathCommand` 已支持 cubicBezTo。

## Decisions

1. `FreeformSpec.Smooth` 为 true 时使用 Catmull-Rom → cubicBezTo。
2. 开放路径：首末段复制端点；闭合路径：点索引 wrap，最后一段回到起点并追加 close。
3. 控制点 c1=p1+(p2-p0)/6、c2=p2-(p3-p1)/6，四舍五入到 EMU。
4. 包围盒/平移/预算仍由 AddFreeform 现有逻辑与 AddCustomShape 负责。
5. 不做压感/自适应拟合。

## Non-goals

压感/自适应拟合、公式求值、组合图、OLE/SmartArt。
