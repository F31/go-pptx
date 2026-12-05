# ADR-045: 3D 柱状图

## 状态

已接受（2026-12-04，v2.4 第九批）。

## 背景

二维图表已覆盖六类；3D 柱使用独立 `bar3DChart`/`view3D`，数据模型与二维柱相同。

## 决策

1. 追加 `ChartBar3D`；String=`bar3D`、PlotElement=`bar3DChart`。
2. 构建 `view3D`（rotX=15, rotY=20, depthPercent=100, rAngAx=1）与 `bar3DChart`（clustered、shape=box、gapWidth/gapDepth=150），写 cat/val 轴。
3. Parse 按 `bar3DChart` 识别；Canonical 允许 `view3D` 并校验子元素白名单，bar3DChart 与 bar 同轴要求。
4. 不做 3D 饼/线/面积、旋转/透视配置、组合图。
5. 客户端差异：PPT 保留 3D；WPS 12 可能规范化为二维 barChart（仍可打开/保存）。

## 后果

- 正向：3D 柱可用；仅追加常量。
- 限制：3D 视图固定；WPS 会降级为二维。
- 验证：单元往返；PowerPoint 保留 view3D/bar3DChart；WPS 保存成功但降级。
