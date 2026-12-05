# ADR-065: 图表轴标题字号与字体族

## 状态

已接受（2026-12-05，v2.4 第二十九批）。

## 决策

1. `ChartAxisOptions.TitleFontSize` ∈ [0,400] pt；0 不写。
2. `TitleFontFamily` 非空时写轴标题 `a:rPr/a:latin@typeface`。
3. 类别轴与值轴共用该格式；回读以首个标题为准。
4. 空标题不写 title，格式字段忽略。
5. CanonicalRichText 允许 `a:latin`。
6. 越界/非法 XML 字符返回 `ErrInvalidArgument`。

## 后果

- 正向：轴标题字号/字体族可写可读。
- 限制：不支持类别/值轴独立格式、旋转、富文本。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 sz/Arial。
