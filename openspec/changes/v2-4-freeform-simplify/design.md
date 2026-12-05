## Context

Freeform 已支持直线/平滑；点过多时命令数膨胀。RDP 能在误差界内删点。

## Decisions

1. `SimplifyTolerance EMU`；0 不简化，负数报错。
2. 按原始页面点计算包围盒；简化在平移后的局部点进行。
3. RDP 使用点到线段垂距；最大距离 > tolerance 才保留。
4. 简化结果少于 2 点时保留原始终点。
5. 与 Smooth/Tension 顺序组合：先 RDP，再 Catmull-Rom。
6. 不解析压感、不做最小二乘贝塞尔拟合。

## Non-goals

压感解析、最小二乘拟合、公式求值、OLE/SmartArt。
