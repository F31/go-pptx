## Why

二维柱/折/饼/圆环/面积/雷达已覆盖后，3D 柱状图仍缺失。3D 柱使用独立 `bar3DChart` 与 `view3D`，数据模型与二维柱相同，是图表类型扩展中风险较低的一项。

## What Changes

- `ChartType` 追加 `ChartBar3D`；String=`bar3D`、PlotElement=`bar3DChart`。
- 构建 `<c:view3D>` + `<c:bar3DChart>`（clustered、shape=box、gapWidth/gapDepth），写 cat/val 轴。
- 解析/Canonical/SetData 接受 3D 柱；Canonical 校验 `view3D` 子元素白名单。
- 失败零残留。

本变更 **不包含** 3D 饼/线/面积、旋转/透视配置、组合图、OLE/SmartArt。

## Capabilities

### New Capabilities

- `chart-bar3d`: 3D 柱状图。

## Impact

- 公共 API：`ChartBar3D` 常量。
- 内部：`internal/chart` types/build/parse/canonical。
- 文档：ADR-045、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：3D 视图参数固定；客户端可能按主题调整。
