## Context

`AddCustomShape` 接收局部坐标路径；调用方常只有页面坐标点。

## Decisions

1. `FreeformSpec.Points []Point` 为页面 EMU 坐标；至少 2 点。
2. 计算 minX/minY/maxX/maxY；宽高必须 >0（线请用连接符）。
3. 点平移到局部坐标，首点 moveTo，其余 lnTo，`Close` 为 true 时追加 close。
4. 直接调用 `AddCustomShape`，复用校验/预算/单事务/读回。
5. 不做平滑拟合/布尔运算/手势 UI。

## Non-goals

平滑曲线拟合、布尔运算、手势 UI、公式求值。
