# go-pptx v2.4.0 发布说明

> v2.3 视觉写入未单独发布，已并入本版；v2.4 高级对象完成功能收口。

## 版本定位

v2.4 在 v2.2 生成基线与 v2.3 视觉写入之上，补齐高级形状、图表、OLE 与组合对象写入能力。API 纯追加，既有 v2.2/v2.3 调用语义不变。

### v2.3 视觉写入（并入）

- 形状/线条填充：solid、linear/path gradient、alpha、dash/cap/join/箭头。
- 页面背景：slide/layout/master 背景与继承，图片背景去重。
- 图片：显式裁剪、格式矩阵、SVG + PNG fallback。
- 主题/版式：主题字体与 12 色、现有 master 上创建版式、未使用版式清理。
- Batch Picture/Chart：与 v2.2 Batch 共用一次提交。

### v2.4 高级对象

- 超链接：外部 URL 与内部页面跳转；协议白名单。
- 自定义几何：custGeom、arcTo、guides；页面坐标 freeform、平滑、tension、RDP 简化。
- 组合/连接符：顶层组合与解散、line/bent/curved 连接符、端点绑定。
- 图片：自定义裁剪几何、透明度。
- 图表：圆环、面积、雷达、3D 柱、散点、气泡、柱状分组、柱+线/面积组合、次坐标轴、图例位置/隐藏/字号/overlay/字体族。
- OLE：嵌入与链接对象、预览图、外部关系与 `p:link`。

## 新增 API（主要）

- `LinkSpec`、`CustomShapeSpec`、`PathCommand`、`GroupSpec`、`ConnectorSpec`、`FreeformSpec`
- `OLEObjectSpec`、`Slide.AddOLEObject`
- `PictureShape.SetCropGeometry` / `SetTransparency`
- `ChartDoughnut` / `ChartArea` / `ChartRadar` / `ChartBar3D` / `ChartScatter` / `ChartBubble`
- `ChartSeries.XValues` / `BubbleSizes`
- `ChartSpec/ChartData`：`LineSeries`、`AreaSeries`、`SecondaryAxis`、`AreaSecondaryAxis`、`BarGrouping`、`LegendPosition`、`LegendHiddenSeries`、`LegendFontSize`、`LegendOverlay`、`LegendFontFamily`
- `FillSpec` / `GradientSpec` / `LineSpec` / `BackgroundSpec` / `Crop` / `SVGPictureSpec` / `ThemeRef` / `MasterRef`

## 关键不变量 v2.2.0 → v2.4.0

| 项 | v2.2.0 | **v2.4.0** | 结论 |
|---|---:|---:|---|
| 公共 API type 总数 | 183 | **206** | +23 |
| `// Stable:` 段落数 | 56 | **62** | +6 |
| Stable 方法数 | 149 | **181** | +32 |
| 错误哨兵数 | 17 | **17** | 不变 |
| 常量数 | 164 | **164** | 不变 |

## 验证

- `go test ./...`、`go test -tags=corpus ./...`
- `go test -race ./pptx ./internal/opc`
- `go vet ./...`、`gofmt -l .`
- `scripts/coverage/gate.sh`：PASSED；pptx **82.2%** / internal/chart **90.1%**
- 交叉构建：js/wasm、windows/amd64、linux/arm64、darwin/arm64
- API golden：206 types / 62 Stable sections / 181 Stable methods / 17 sentinels

## 三客户端矩阵

- PowerPoint 16.0 / WPS 12.0：11 页综合样本 `OPEN=ok SAVE=ok`
- LibreOffice 24.2：PDF 导出通过
- OLE 嵌入/链接样本：PowerPoint/WPS 打开重存通过，LibreOffice PDF 通过
- v2.3 视觉矩阵：5 个样本 × 2 客户端 10/10 通过
- WPS 对 3D 柱可能降级为二维，已记录

## 已知限制

- SmartArt 未实现；公式求值、压感/最小二乘拟合、alpha mask 几何未实现。
- OLE 仅嵌入/链接与预览，不控制激活策略或链接自动更新。
- 连接符绑定端点后不会在形状移动时自动重路由。
- 图例边框/布局、ea/cs 字体未实现。
- EMF/WMF 只做头部尺寸探测；pattern/effect、新 master、tile 背景仍不支持。

## Feedback

- Issue tracker: <https://github.com/F31/go-pptx/issues>
- Email: jinfeng105@126.com / jinfeng105@gmail.com
