# go-pptx v2.4.1 发布说明

> v2.4.0 后的兼容性增量：图例/轴标题样式、双轴系列、连接符路由与形状定位。纯追加式 API。

## 版本定位

v2.4.1 在 v2.4.0 高级对象基础上补齐常用图例/标题样式、双轴图与形状移动重路由；不改变既有调用语义。

## 新增能力

### 图例

- `ChartLegendLayout`：manualLayout（factor x/y/w/h）。
- `ChartLegendBorder`：实线/noLine 边框。
- `ChartLegendFill`：背景填充/noFill。
- 图例字号、字体族、位置、隐藏项、overlay。

### 标题

- 类别/值/次值/次类别轴标题。
- 轴标题字号/字体族/旋转；按轴独立覆盖。
- `ChartTitleRun` 富文本：粗体/斜体/字号/字体族/颜色/主题色/下划线/删除线。
- 主图表标题 `TitleRuns`。

### 图表组合与双轴

- 折线图次轴系列 `SecondaryLineSeries`。
- 柱状图次轴系列 `SecondaryBarSeries`。
- 次值轴/次类别轴标题。

### 连接符与形状

- `ConnectorSpec.AutoRoute`：创建期按双端点形状自动计算 xfrm/flip。
- `Slide.SetShapePosition`：移动顶层形状并同事务重路由绑定连接符。

### OLE

- `OLEObjectSpec.ShowAsIcon`：图标显示。
- `OLEObjectSpec.LinkManualUpdate`：链接手动更新。

## 关键不变量 v2.4.0 → v2.4.1

| 项 | v2.4.0 | **v2.4.1** |
|---|---:|---:|
| 公共 API type 总数 | 206 | **210** |
| `// Stable:` 段落数 | 62 | **62** |
| Stable 方法数 | 181 | **182** |
| 导出方法数 | 194 | **195** |
| 错误哨兵数 | 17 | **17** |
| 常量数 | 164 | **164** |

## 验证

- `go test ./...`、`go test -tags=corpus ./...`、race、vet、gofmt、交叉构建通过。
- coverage gate PASSED：pptx **82.1%** / internal/chart **90.1%**。
- PowerPoint 16 / WPS 12 / LibreOffice 24.2：13 页综合样本 `OPEN=ok SAVE=ok`，LibreOffice PDF 通过。
- 已知客户端行为：PowerPoint 在图例同时有 manualLayout 时可能丢弃 spPr/txPr；WPS 对 3D 柱可能降级。

## 已知限制

- SmartArt、公式求值、压感/最小二乘拟合、alpha mask 几何未实现。
- 连接符为矩形边界近似；不支持避障或站点精确锚定。
- 轴标题不支持超链接/渐变/阴影/发光。
- OLE 不创建自定义图标文件，不解析嵌入负载。
