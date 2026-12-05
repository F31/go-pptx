## 1. 基线与契约

- [x] 1.1 复核 V2.7 的 `LINE-02` / `BG-01` / `LAYOUT-02` / `THEME-02` / `FILL-01` / `IMAGE-02` 与 V2.2 已发布 API 的边界
- [x] 1.2 冻结新增公共 API 名称与签名（`FillSpec`、`LineSpec`、`BackgroundSpec`、`MasterRef`、`LayoutSpec`、`Crop`、`SVGPictureSpec`、`Batch.AddPicture/AddChart`）
- [x] 1.3 新增 ADR-036：视觉写入 DTO、资源预算、SVG 安全与主题/版式最小写侧
- [x] 1.4 更新 `pptx/api_surface_test.go` 预期计数与 Stable/Experimental 标注
- [x] 1.5 记录 `MaxGradientStops` / `MaxSVGBytes` / `MaxBackgroundMediaBytes` / `MaxLayouts` 默认值与错误码

## 2. 形状填充与线条

- [x] 2.1 实现 `FillSpec` / `GradientStopSpec` 及校验（色标数、位置递增、alpha、scheme/sRGB）
- [x] 2.2 实现 `internal/document/geometry` 的 `BuildFillFragment` 与 `BuildLineFragment`
- [x] 2.3 实现形状 `SetFill` 写侧（定位并替换/插入 `a:spPr` 填充子元素）
- [x] 2.4 实现形状 `SetLine` 写侧（width/fill/dash/cap/join/head/tail）
- [x] 2.5 增加 AutoShape/TextBox 的 solid/linear/path gradient/alpha 往返测试
- [x] 2.6 增加 dash/cap/join/arrow 与非法枚举/负数线宽的测试
- [x] 2.7 增加 pattern/effect 显式拒绝与零残留测试
- [x] 2.8 记录填充/线条三客户端金样（solid、linear、path、半透明、虚线、箭头）

## 3. 页面背景

- [x] 3.1 实现 `BackgroundSpec`（FollowMaster / solid / gradient / image）与背景读取
- [x] 3.2 实现 `Slide.SetBackground`，写入 `p:cSld/p:bg`
- [x] 3.3 实现 `LayoutRef.SetBackground` 与 `MasterRef.SetBackground`
- [x] 3.4 实现背景图片 media Part 暂存、hash 去重与关系写入
- [x] 3.5 增加纯色/渐变背景往返与本地/继承状态测试
- [x] 3.6 增加图片背景去重、越界预算、SVG 安全拒绝测试
- [x] 3.7 记录 slide/layout/master 背景继承三客户端金样

## 4. 图片写入

- [x] 4.1 扩展 `PictureSpec.Crop`，实现 `a:srcRect` 与边界校验
- [x] 4.2 扩展媒体探测：GIF/BMP/TIFF/EMF/WMF 头部尺寸与 MIME/Ext
- [x] 4.3 实现 `SVGPictureSpec`（SVG + PNG fallback）与安全白名单
- [x] 4.4 实现 SVG 扩展 Part/关系写入，URI 以真实客户端导出样本冻结
- [x] 4.5 增加 crop、格式矩阵、不支持格式零残留测试
- [x] 4.6 增加 SVG 合法/脚本/foreignObject/外部 URL/超预算测试
- [x] 4.7 记录 PNG/JPEG/GIF/BMP/TIFF/SVG 三客户端渲染与 fallback 金样；EMF/WMF 仅记录头部探测（无可靠写入样本）

## 5. 主题与版式

- [x] 5.1 实现 `Presentation.Theme()` 与 `ThemeFonts` / `ThemeColors` 写侧
- [x] 5.2 实现主题字体/12 色写入并保留 `a:fmtScheme` 与 extLst
- [x] 5.3 实现 `MasterRef` 与 `Presentation.Master(index)`
- [x] 5.4 实现 `MasterRef.AddLayout(LayoutSpec)`：layout XML、rels、ID、Content Types
- [x] 5.5 实现 `Presentation.RemoveUnusedLayouts()` 与引用保护
- [x] 5.6 增加主题字体/颜色往返、显式字体不受影响测试
- [x] 5.7 增加 AddLayout/ID 冲突/跨文档/RemoveUnusedLayouts 测试
- [x] 5.8 记录版式切换/重置幻灯片/主题字体三客户端金样

## 6. Batch 媒体与图表

- [x] 6.1 实现 `Batch.AddPicture`，复用媒体探测/去重/crop 校验
- [x] 6.2 实现 `Batch.AddChart`，提交前完成 chart/workbook 校验
- [x] 6.3 Commit 扩展为 slide + media/chart Parts + rels 的单事务
- [x] 6.4 增加混合批次顺序、媒体/chart 关系、revision 一次递增测试
- [x] 6.5 增加非法图片/图表导致零残留测试
- [x] 6.6 增加 Batch Picture/Chart 基准并纳入 perf 报告

## 7. Capability 与文档

- [x] 7.1 capability 追加 `fill.write` / `line.write` / `background` / `image.crop` / `image.svg` / `theme.write` / `layout.create` / `batch.media`
- [x] 7.2 重新生成 `docs/api-reference.md` 并同步中英文 README 计数
- [x] 7.3 更新 `CHANGELOG.md` 与 `docs/RELEASE-NOTES-v2.3.0.md`
- [x] 7.4 更新 `docs/architecture-current.md` 与 `docs/client-compat-matrix-v2.3.md`
- [x] 7.5 更新 `docs/go-pptx 能力缺口补丁方案 V2.8.1-patch.md` 的完成状态

## 8. 验证与发布门禁

- [x] 8.1 `go build ./...`、`go vet ./...`、`gofmt -l .` 干净
- [x] 8.2 `go test ./...` 与 `go test -tags=corpus ./...` 全过
- [x] 8.3 `go test -race ./pptx ./internal/opc` 通过
- [x] 8.4 `scripts/coverage/gate.sh` 通过且不降低既有包覆盖率
- [x] 8.5 `TestAPIFrozen*`、`TestErrorSentinels`、`TestNoBuildConstraints` 通过
- [x] 8.6 `scripts/perf/smoke.sh` 与新增 Batch 媒体基准通过
- [x] 8.7 js/wasm、wasip1/wasm、linux/darwin arm64、windows amd64 交叉构建
- [x] 8.8 三客户端矩阵：PowerPoint/WPS/LibreOffice 打开/重存/截图无修复提示
- [x] 8.9 B1 字节保真与 S1 保存确定性断言保持通过
- [x] 8.10 `openspec validate v2-3-visual-write --strict` 通过
