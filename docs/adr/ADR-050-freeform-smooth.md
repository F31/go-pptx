# ADR-050: 平滑 freeform

## 状态

已接受（2026-12-04，v2.4 第十四批）。

## 背景

`AddFreeform` 只写直线段；手势输入通常需要平滑曲线。`PathCommand` 已支持 cubicBezTo。

## 决策

1. `FreeformSpec.Smooth` 为 true 时使用 Catmull-Rom → cubicBezTo。
2. 开放路径首末复制端点；闭合路径索引 wrap、最后回到起点并追加 close。
3. 控制点 c1=p1+(p2-p0)/6、c2=p2-(p3-p1)/6，四舍五入到 EMU。
4. 包围盒/平移/预算/事务仍复用 AddFreeform/AddCustomShape。
5. 不做压感/自适应拟合。

## 后果

- 正向：页面点可生成平滑开放/闭合 freeform；纯字段追加。
- 限制：近似拟合，控制点取整可能产生 1 EMU 误差。
- 验证：单元开放/闭合命令数；PowerPoint/WPS/LibreOffice 打开重存。
