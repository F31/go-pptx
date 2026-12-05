# ADR-071: 轴标题按轴独立字号/字体族

## 状态

已接受（2026-12-05，v2.4 第三十五批）。

## 决策

1. 追加 `CategoryTitleFontSize` / `ValueTitleFontSize` / `SecondaryValueTitleFontSize`；0 回退 `TitleFontSize`。
2. 追加 `CategoryTitleFontFamily` / `ValueTitleFontFamily` / `SecondaryValueTitleFontFamily`；空回退 `TitleFontFamily`。
3. 每轴构建时先解析覆盖值，再写 `a:rPr@sz` 与 `a:latin`。
4. parse 各轴独立回读；共享字段保留首个/回退值以兼容旧数据。
5. 所有字号/字体族沿用 0..400 与 XML 转义校验。

## 后果

- 正向：类别/值/次值轴可分别设字号与字体族；无新类型。
- 限制：不支持任意富文本；客户端可能按主题字体渲染。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 10/12/9pt 与字体族。
