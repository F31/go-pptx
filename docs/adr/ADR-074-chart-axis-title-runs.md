# ADR-074: 轴标题富文本 runs

## 状态

已接受（2026-12-05，v2.4 第三十八批）。

## 决策

1. 新增 `ChartTitleRun`：Text/Bold/Italic/Size/FontFamily/Color。
2. `ChartAxisOptions` 追加 Category/Value/SecondaryValue 的 Runs。
3. Runs 非空时优先于纯 Text，每 run 写 `a:r/a:rPr/a:t`。
4. Color 只支持 RRGGBB；Size 0..400；字体族 XML 转义。
5. parse 在 >1 run 或存在非默认格式时回填 Runs。
6. CanonicalRichText 允许 rPr 下 solidFill/srgbClr；fill 必须写在 latin 之前。
7. 不做下划线/删除线/超链接/主题色。

## 后果

- 正向：轴标题可混排粗体/斜体/字号/字体族/颜色；type 计数 209→210。
- 限制：客户端可能重写为单 run；不支持主题色。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 Q/uarter 与蓝色粗体。
