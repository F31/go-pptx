# v2.2 生成基线三客户端兼容矩阵

- 日期：2026-12-04
- 范围：默认标准版式、`AddSlideWithPlaceholders`、创建期尺寸、Batch、创建侧富文本
- 样本生成器：`scripts/gen_generation`
- 自动化脚本：`scripts/l3/generation_matrix.sh`
- 证据目录：`.l3-output/generation/`（本地，gitignore）

## 环境

| 客户端 | 版本 | 方式 |
|---|---|---|
| Microsoft PowerPoint | 16.0 | COM Windows 宿主机 |
| WPS 演示 | 12.0 | COM Windows 宿主机 |
| LibreOffice Impress | 24.2.7.2 | headless Linux |

## 样本

| 样本 | 覆盖点 | 页数 |
|---|---|---|
| `01-new.pptx` | `New()` 默认模板、4 个标准版式 | 0 |
| `02-title-slide.pptx` | Title Slide 占位符克隆、ctrTitle/subTitle 写入 | 1 |
| `03-title-and-content.pptx` | Title and Content 占位符克隆、富文本 bullet/多 Run | 1 |
| `04-two-content.pptx` | Two Content 双 body 占位符（idx 1/2） | 1 |
| `05-batch.pptx` | `Batch.AddTextBox/AddAutoShape/AddTable` 单事务提交 | 1 |
| `06-custom-size.pptx` | `WithSlideSize` 4:3 写入 + Title Slide 占位符 | 1 |

## 打开 / 重存结果

判定：`OPEN=ok` 表示 COM `Presentations.Open` 在 50s 超时窗口内返回；
若客户端弹出修复对话框，打开会阻塞并被 runner 判为 `RESULT_TIMEOUT_REPAIR_PROMPT`。
`SAVE=ok` 表示另存为 `.pptx` 成功。

| 样本 | PowerPoint 16.0 | WPS 12.0 |
|---|---|---|
| `01-new` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `02-title-slide` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `03-title-and-content` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `04-two-content` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `05-batch` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |
| `06-custom-size` | OPEN=ok · SAVE=ok | OPEN=ok · SAVE=ok |

12/12 通过，无修复提示、无打开失败、无另存失败。

## 截图与渲染证据

| 证据 | 数量 | 位置 |
|---|---|---|
| PowerPoint 逐页 PNG（1280×720；4:3 样本 1280×960） | 5 | `.l3-output/generation/screenshots/ppt/` |
| WPS 逐页 PNG（1280×720；4:3 样本 1280×960） | 5 | `.l3-output/generation/screenshots/wpp/` |
| LibreOffice PDF（原始 + ppt/wpp 重存各一组） | 18 | `.l3-output/generation/libreoffice/` |
| LibreOffice PNG | 18 | `.l3-output/generation/screenshots/libreoffice/` |
| 运行日志 | 1 份 | `.l3-output/generation/matrix.log` |
| 原始/重存文件 SHA256 | 1 份 | `.l3-output/generation/sha256.txt` |

`01-new` 为 0 页，因此没有单页截图；其打开/重存仍通过。

OCR 抽查（PowerPoint/WPS 截图）确认文字实际渲染：

- `03-title-and-content`：`Title and Content`、`Body placeholder`、`bold normal` 可见。
- `05-batch`：`Batch TextBox`、`AutoShape`、表格 `A B C / 1 2 3` 可见。
- `06-custom-size`：`4:3 Custom Size`、`9144000 x 6858000 EMU` 可见。

LibreOffice 对原始与重存文件的文本抽取也一致：

```text
03-title-and-content.pdf            Title and Content Body placeholder 第二行正文 • bold normal
03-title-and-content.ppt-resaved.pdf Title and Content • Body placeholder • 第二行正文 • bold normal
03-title-and-content.wpp-resaved.pdf Title and Content Body placeholder 第二行正文 • bold normal
```

OCR 对中文仅作存在性抽查，不替代人工像素级复核；截图已归档供发布前人工查看。
