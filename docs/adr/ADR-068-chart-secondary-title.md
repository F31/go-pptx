# ADR-068: 次值轴标题

## 状态

已接受（2026-12-05，v2.4 第三十二批）。

## 决策

1. `SecondaryValueTitle` 只写次值轴；`SecondaryValueTitleRotation` 控制旋转。
2. 复用 `TitleFontSize` / `TitleFontFamily`。
3. 仅当 `SecondaryAxis` 或 `AreaSecondaryAxis` 为 true 时允许非空标题。
4. parse 在非散点/气泡且有两个 valAx 时，将第二个标题读入次值轴字段。
5. 标题/旋转沿用现有转义与 [-90,90] 校验。

## 后果

- 正向：双轴图可区分主轴/次轴语义。
- 限制：不支持次类别轴标题、次值轴独立字号/字体族。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 Amount/Rate。
