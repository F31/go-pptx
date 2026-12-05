# v2.3 视觉写入三客户端兼容矩阵

- 日期：2026-12-04
- 样本生成器：`scripts/gen_visual`
- 自动化：`scripts/l3/visual_matrix.sh`
- 证据：`.l3-output/visual/`（本地，gitignore）

## 环境

| 客户端 | 版本 | 方式 |
|---|---|---|
| Microsoft PowerPoint | 16.0 | COM Windows 宿主机 |
| WPS 演示 | 12.0 | COM Windows 宿主机 |
| LibreOffice Impress | 24.2.7.2 | headless Linux |

## 样本与覆盖

| 样本 | 覆盖点 |
|---|---|
| `01-fill-line.pptx` | solid/linear/path gradient、alpha、dash、cap/join、arrow、no-line |
| `02-background.pptx` | master 渐变背景、layout follow-master、slide 图片背景 |
| `03-image-crop-svg.pptx` | 显式 crop、SVG + PNG fallback、GIF/BMP/TIFF 格式矩阵、媒体去重 |
| `04-theme-layout.pptx` | 主题字体/颜色、AddLayout、占位符克隆 |
| `05-batch-media.pptx` | Batch TextBox + Picture + Chart 单事务 |

## 打开 / 重存

| 样本 | PowerPoint 16.0 | WPS 12.0 |
|---|---|---|
| `01-fill-line` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `02-background` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `03-image-crop-svg` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `04-theme-layout` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `05-batch-media` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |

10/10 通过；无修复提示、无打开/另存失败。

## 证据

| 证据 | 数量 | 位置 |
|---|---|---|
| PowerPoint PNG（1280×720 或按比例） | 5 | `.l3-output/visual/screenshots/ppt/` |
| WPS PNG | 5 | `.l3-output/visual/screenshots/wpp/` |
| LibreOffice PDF | 15 | `.l3-output/visual/libreoffice/` |
| LibreOffice PNG | 15 | `.l3-output/visual/screenshots/libreoffice/` |
| 运行日志 / SHA256 | 各 1 | `.l3-output/visual/matrix.log`、`sha256.txt` |

## 文本 / OCR 抽查

- `01-fill-line`：`Gradient + dash` 可见；渐变与虚线截图归档。
- `02-background`：标题/正文可见；master/layout/slide 背景均无修复提示。
- `04-theme-layout`：`Theme fonts + new layout` 可见。
- `05-batch-media`：`Batch media + chart`、柱/线图表与图片可见。
- `03-image-crop-svg` 无文本；PowerPoint/WPS 重存文件仍保留 `svgBlip` 扩展，截图颜色分布确认图片区域渲染。
- EMF/WMF 只做头部探测（见 `internal/document/media` 单测），未纳入 Excel 渲染样本；TIFF/BMP/GIF 已纳入客户端打开/重存。

## 备注

- PowerPoint 16.0 重存 SVG 样本时保留 SVG 主资产；WPS 保留 PNG + SVG。
- OCR 仅作存在性抽查，不替代人工像素级复核；截图已归档。
