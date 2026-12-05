# ADR-036: v2.3 视觉写入（Fill/Line、Background、Image、Theme/Layout、Batch Media）

- 状态：Accepted
- 日期：2026-12-04
- 关联：V2.7 `FILL-01/LINE-02/BG-01/IMAGE-02/THEME-02/LAYOUT-02`；ADR-015、ADR-019、ADR-035

## Context

v2.2.0 已完成生成基线，但形状仍以默认外观为主：fill/line 只有读侧，页面无背景写入，图片只支持 PNG/JPEG，主题与版式不可写，Batch 不含 Picture/Chart。生成类用户与 pdf2pptx 需要可显式写入的视觉属性，并保持字节保真编辑和单事务语义。

## Decision

1. **新增最小写侧 DTO**：`FillSpec`、`LineSpec`、`BackgroundSpec`、`Crop`、`SVGPictureSpec`、`ThemeFonts`、`ThemeColors`、`LayoutSpec`、`PlaceholderSpec`。输入意图与读侧 `FillInfo`/`LineStyle` 分离；零值不写 XML。
2. **填充/线条编码集中**：solid / linear / path gradient + alpha；line width/dash/cap/join/head/tail。pattern fill、effects、图片填充显式 `ErrUnsupportedEdit`。
3. **背景三层共享**：`Slide.SetBackground` / `LayoutRef.SetBackground` / `MasterRef.SetBackground` 共用 `p:bg` 写入；`FollowMaster` 删除本地背景；图片背景复用媒体去重，首版仅 stretch。
4. **图片写侧**：显式 `a:srcRect` 裁剪；格式矩阵 PNG/JPEG/GIF/BMP/TIFF/EMF/WMF；SVG + 必选 PNG fallback，主 blip 指 fallback，SVG 通过 `asvg:svgBlip` 扩展。SVG 只存储不解析，拒绝 script/foreignObject/外部 href。
5. **主题与版式最小写侧**：`Theme().SetFonts/SetColors` 只写 major/minor latin/ea/cs 与 12 色，保留 fmtScheme；`MasterRef.AddLayout` 只创建版式，不创建新 master；`RemoveUnusedLayouts` 保留标准版式与仍被引用的版式。
6. **Batch 媒体/图表**：`Batch.AddPicture/AddChart` 与 TextBox/AutoShape/Table 共用一次 `MultiPartPlan` 提交；失败零残留。
7. **资源预算**：`MaxSVGBytes`、`MaxGradientStops`（实现按色标数校验）、媒体沿用现有 512 MiB 暂存上限。

## Consequences

- 纯追加式 API；既有 `Fill()/Line()/AddPicture` 行为不变。
- 渐变/透明、SVG fallback、背景继承、版式切换的客户端差异最大，必须金样先行。
- 图片格式矩阵中 TIFF/EMF/WMF 只做头部尺寸探测，不保证所有客户端渲染。
- `LayoutSpec` 首版只覆盖占位符与纯色/渐变背景；复杂母版样式与几何裁剪后续扩展。
- SVG 扩展 URI 先用 `{96DAC541-7B7A-43D3-8B79-37D633B846F1}`，已通过 PowerPoint/WPS 打开与重存验证。
