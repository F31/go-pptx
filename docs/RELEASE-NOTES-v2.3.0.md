# go-pptx v2.3.0 发布说明（草稿）

> 状态：历史草稿。v2.3 未单独发布，已并入 v2.4.0；下方 API 数字为当时目标，最终数字见 v2.4.0 发布说明。

## 版本定位

v2.3 在 v2.2 生成基线上补齐“视觉写入”：

1. 形状/线条填充：solid、linear/path gradient、alpha、dash/cap/join/箭头。
2. 页面背景：slide/layout/master 背景与继承，图片背景去重。
3. 图片：显式裁剪、格式矩阵、SVG + PNG fallback。
4. 主题/版式：主题字体与 12 色写入、现有 master 上的版式创建、未使用版式清理。
5. Batch Picture/Chart：与 v2.2 单事务 Batch 合并。

## 新增 API

- `FillSpec` / `GradientSpec` / `GradientStopSpec` / `LineSpec` / `DashStopSpec`
- `Shape.SetFill` / `Shape.SetLine`
- `BackgroundSpec` / `BackgroundInfo` / `BackgroundImage`
- `Slide.SetBackground` / `LayoutRef.SetBackground` / `MasterRef.SetBackground`
- `Crop` + `PictureSpec.Crop`
- `SVGPictureSpec` + `Slide.AddPictureWithSVG`
- `ThemeRef` / `ThemeFonts` / `ThemeColors` + `Presentation.Theme`
- `MasterRef` / `LayoutSpec` / `PlaceholderSpec` + `Presentation.Master/Masters` + `MasterRef.AddLayout` + `Presentation.RemoveUnusedLayouts`
- `Batch.AddPicture` / `Batch.AddChart`

## 关键不变量 v2.2.0 → v2.3.0

| 项 | v2.2.0 | **v2.3.0** | 结论 |
|---|---:|---:|---|
| 公共 API type 总数 | 183 | **200** | +17 |
| `// Stable:` 段落数 | 56 | **62** | +6 |
| Stable 方法数 | 149 | **166** | +17 |
| 错误哨兵数 | 17 | **17** | 不变 |

## 验证

- `go build ./...` / `go vet ./...` / `gofmt -l .`
- `go test ./...`
- `go test -tags=corpus ./...`（发布前复跑）
- `go test -race ./pptx ./internal/opc`
- `scripts/coverage/gate.sh`（PASSED；pptx 82.6%，media 92.1%）
- `TestAPIFrozen*`（200 types / 62 Stable sections / 166 Stable methods / 17 sentinels）
- `BenchmarkBatchAddPictureChart`：约 3.09ms/op（1x，本机）
- 交叉构建 js/wasm、wasip1/wasm、linux/darwin arm64、windows amd64（发布前复跑）

## 三客户端矩阵

详见 [`docs/client-compat-matrix-v2.3.md`](./client-compat-matrix-v2.3.md)。

- 5 个视觉样本 × PowerPoint 16.0 / WPS 12.0：10/10 `OPEN=ok SAVE=ok`
- LibreOffice 24.2.7.2：15 份 PDF / 15 张 PNG
- 截图、重存文件、日志与 SHA256：`.l3-output/visual/`

## 已知限制

- `LAYOUT-02` 只创建版式，不创建新 master；LayoutSpec 首版不含任意 shapes。
- 图片格式矩阵已加入 GIF/BMP/TIFF 客户端样本；EMF/WMF 只做头部尺寸探测，不保证所有客户端渲染。
- 几何裁剪依赖后续 `GEOM-03`；本版只有矩形 `a:srcRect`。
- 背景图片首版仅 stretch，不支持 tile；pattern/effect 仍不支持。
- SVG 扩展 URI 已通过 PowerPoint/WPS 打开与重存验证，但仍需人工像素复核。
- Table 对角线/样式矩阵、LINK/GRP/GEOM 不在本版。

## Feedback

- Issue tracker: <https://github.com/F31/go-pptx/issues>
- Email: jinfeng105@126.com / jinfeng105@gmail.com
