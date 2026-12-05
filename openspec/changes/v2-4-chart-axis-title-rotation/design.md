## Context

轴标题 `a:bodyPr` 支持 rot 属性；类别/值轴需要不同旋转。

## Decisions

1. `CategoryTitleRotation` 只作用于类别轴；`ValueTitleRotation` 只作用于值轴。
2. 单位度，范围 [-90,90]；写 `rot=度*60000`。
3. 0 不写 rot，保持客户端默认。
4. 散点/气泡 X 轴用 CategoryTitleRotation，Y 轴用 ValueTitleRotation。
5. 解析 bodyPr@rot / 60000 回读。

## Non-goals

任意富文本、类别/值轴独立字号/字体族。
