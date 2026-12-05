## Context

次坐标轴由第二条 valAx 表示；`BuildValAxFragment` 已支持标题。

## Decisions

1. `SecondaryValueTitle` 只写次值轴；`SecondaryValueTitleRotation` 控制其旋转。
2. 复用 `TitleFontSize` / `TitleFontFamily`。
3. 仅当 `SecondaryAxis` 或 `AreaSecondaryAxis` 为 true 时允许非空标题。
4. parse 在非散点/气泡且有两个 valAx 时，把第二个标题读入次值轴字段。
5. 范围/转义校验与现有轴标题一致。

## Non-goals

次类别轴标题、次值轴独立字号/字体族、任意富文本。
