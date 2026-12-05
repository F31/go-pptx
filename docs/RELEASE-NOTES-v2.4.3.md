# go-pptx v2.4.3 发布说明

> v2.4.2 后的图表能力增量：area+line 组合、系列标签/样式/标记、轴网格线与数字格式。纯追加式 API。

## 版本定位

v2.4.3 聚焦图表表达力：补齐常用组合、系列视觉配置、轴样式与格式。保持 v2.4.x 既有调用语义不变。

## 新增能力

### 图表组合

- `ChartArea` 支持 `LineSeries` 叠加。
- `SecondaryAxis` 支持 `area+line`。
- 次轴线、canonical、读回与 workbook 系列顺序对齐。

### 系列级数据标签

- `ChartSeries.DataLabel`。
- 支持主系列与常见 overlay：
  - bar / line
  - line overlay / secondary line overlay
  - area overlay（默认位置）
  - secondary bar overlay
- 位置按图表类型限制：
  - bar / line / line overlay / secondary bar overlay：空或 `ctr`
  - area / pie / doughnut / radar / bar3D / area overlay：仅空
- 折线、面积、次轴柱 overlay 标签已做客户端验证。

### 系列样式

- `ChartSeries.Style`：`ChartSeriesStyle`。
- 支持：
  - `a:solidFill`
  - `a:ln/a:solidFill`
  - `a:ln@w`
- 颜色支持 sRGB 或主题色。

### 系列标记

- `ChartSeries.Marker`：`ChartMarker`。
- 支持 symbol/size/纯色填充/线条。
- symbol：circle/square/diamond/triangle/x/star/dot/plus/dash/none/auto。
- 仅 line / scatter / bubble 系列。

### 轴样式

- `ChartAxisOptions` 支持值轴/类别轴主次网格线：
  - 线宽
  - sRGB / 主题色
  - `NoLine`
- `ChartAxisOptions` 支持数字格式：
  - `ValueNumberFormat`
  - `CategoryNumberFormat`
  - `SecondaryValueNumberFormat`

## 关键不变量 v2.4.2 → v2.4.3

| 项 | v2.4.2 | **v2.4.3** |
|---|---:|---:|
| 公共 API type 总数 | 217 | **221** |
| `// Stable:` 段落数 | 69 | **73** |
| Stable 符号数 | 92 | **96** |
| Stable 方法数 | 182 | **182** |
| 导出方法数 | 195 | **195** |
| 顶层函数数 | 41 | **41** |
| 错误哨兵数 | 17 | **17** |
| 常量数 | 164 | **164** |

## 验证

- `go test ./...`、`go test -tags=corpus ./...`、race、vet、gofmt、WASM/Windows 交叉构建通过。
- coverage gate PASSED：pptx **82.4%** / internal/chart **90.2%** / internal/document/geometry **90.7%** / internal/document/style **90.9%**。
- PowerPoint 16 / WPS 12：13 页综合样本打开、重存通过。
- LibreOffice 24.2：PDF 转换通过。
- 客户端重存验证：area+line、系列标签/样式/标记、网格线、数字格式均保留。

## 已知客户端行为

- 系列标签位置与图表类型强相关；不适用位置会导致 PowerPoint 拒收整包，因此按类型收紧。
- PowerPoint 会把系列级标签展开为按点标签，属正常归一化。
- 区域 overlay 标签仅接受默认位置；`ctr` 会触发 PowerPoint 拒收。
- 标记仅对 line/scatter/bubble 有效；bar/area marker 被拒绝。

## 已知限制

- 未实现 scatter+line、area+bar 等其它组合。
- 系列标签位置矩阵仅覆盖已客户端验证的子集。
- 系列样式仅纯色填充/线条，不支持渐变/图案/图片填充、dash/cap/join。
- 标记不支持 3D/渐变/图片、逐点标记。
- 网格线不支持次轴独立配置。
- 数字格式不支持 `sourceLinked=1`、本地化格式解析、逐标签格式。
