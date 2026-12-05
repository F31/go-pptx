# go-pptx v2.4.2 发布说明

> v2.4.1 后的能力增量：最小二乘 freeform、guide 公式求值、表格双对角线/样式 ID、连接符站点锚定、形状效果写入。纯追加式 API。

## 版本定位

v2.4.2 面向“生成质量与几何/样式表达”补齐：freeform 拟合、表格对角线、连接符站点、七类形状效果。保持 v2.4.x 既有调用语义不变。

## 新增能力

### Freeform 与几何

- `FreeformSpec.LeastSquares`：打开点序列分段三次贝塞尔最小二乘拟合；奇异/不足回退；`Close` 显式拒绝。
- `EvalGeomFormula`：求值 DrawingML `a:gd@fmla` 前缀公式。
- 支持 `val/abs/at2/cat2/cos/max/min/mod/pin/sat2/sin/sqrt/tan` 与 `*/`、`+-`、`+/`、`?:`、`ifelse`。

### 表格

- `CellBordersSpec.TlToBr` / `BlToTr`：双对角线边框。
- `TableSpec.StyleID`：写 `a:tblPr/a:tableStyleId`，引用 PowerPoint 内置/自定义样式。
- 读侧优先标准子元素，兼容旧 `tableStyleId` 属性。
- `EffectiveCellStyle.Borders` 暴露两条对角线。

### 连接符

- `ConnectorSpec.UseSites`：AutoRoute 按站点锚定。
- 支持 `rect` / `roundRect` 4 站点、`ellipse` 8 站点。
- `SetShapePosition` 重路由保留站点模式。

### 形状效果写入

- `ShadowSpec`：外阴影。
- `GlowSpec`：发光。
- `SoftEdgeSpec`：柔边。
- `ReflectionSpec`：倒影。
- `InnerShadowSpec`：内阴影。
- `FillOverlaySpec`：填充覆盖。
- `BlurSpec`：模糊。
- 对应 `Set*/Clear*`；保留 `effectLst` 内其它效果。

## 关键不变量 v2.4.1 → v2.4.2

| 项 | v2.4.1 | **v2.4.2** |
|---|---:|---:|
| 公共 API type 总数 | 210 | **217** |
| `// Stable:` 段落数 | 62 | **69** |
| Stable 符号数 | 85 | **92** |
| Stable 方法数 | 182 | **182** |
| 导出方法数 | 195 | **195** |
| 顶层函数数 | 40 | **41** |
| 错误哨兵数 | 17 | **17** |
| 常量数 | 164 | **164** |

## 验证

- `go test ./...`、`go test -tags=corpus ./...`、race、vet、gofmt、WASM/Windows 交叉构建通过。
- coverage gate PASSED：pptx **82.4%** / internal/chart **90.2%** / internal/document/geometry **90.7%** / internal/document/style **90.9%**。
- PowerPoint 16 / WPS 12：13 页综合样本打开、重存通过。
- LibreOffice 24.2：PDF 转换通过。
- 客户端重存验证：表格 styleId/对角线、连接符站点、七类效果均保留；`a:blur@grow` 可能被丢弃。

## 已知客户端行为

- PowerPoint 同一 `effectLst` 同时存在 `outerShdw + glow` 时，重存可能只保留阴影。
- `fillOverlay` 颜色必须包在 `a:solidFill` 内；直接颜色会导致 PowerPoint 拒收。
- PowerPoint 16 拒收 `p:cxnSp` 内 `a:custGeom` 连接符，因此自动避障未启用。

## 已知限制

- SmartArt 暂缓。
- 连接符站点仅覆盖 `rect` / `roundRect` / `ellipse`；自动避障未实现。
- 无内置渲染器，不直接输出 PDF/PNG。
- 不支持 OMML 数学公式、动画/切换完整写入、图片 alpha mask/图层蒙版。
- 图表组合仍以 bar+line/area、line 双轴、bar 双轴为主。
