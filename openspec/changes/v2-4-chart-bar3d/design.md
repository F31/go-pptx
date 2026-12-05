## Context

3D 柱与二维柱共用 categories/series/axes；区别是 `c:chart` 下的 `c:view3D` 和 plotArea 下的 `c:bar3DChart`。

## Decisions

1. 追加 `ChartBar3D`，保持既有 iota 值不变。
2. 构建 `view3D`（rotX=15, rotY=20, depthPercent=100, rAngAx=1）+ `bar3DChart`（barDir=col, grouping=clustered, shape=box, gapWidth/gapDepth=150）+ cat/val 轴。
3. Parse 通过 `bar3DChart` 识别；`ChartTypeFromPlot` 映射。
4. Canonical 允许 `c:view3D`，并校验其子元素白名单；bar3DChart 与 bar 同轴要求。
5. 不做 3D 饼/线/面积、旋转/透视字段、组合图。

## Non-goals

3D 饼/线/面积、旋转/透视配置、组合图、OLE/SmartArt。
