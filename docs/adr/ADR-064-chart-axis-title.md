# ADR-064: 图表坐标轴标题

## 状态

已接受（2026-12-05，v2.4 第二十八批）。

## 决策

1. `ChartAxisOptions.CategoryTitle` 写 catAx/dateAx 的 `c:title`。
2. `ValueTitle` 写 valAx 的 `c:title`。
3. 散点/气泡第一个 valAx（X）复用 `CategoryTitle`，第二个 valAx（Y）用 `ValueTitle`。
4. 标题为纯文本 rich 子树：`bodyPr/lstStyle/p/r/rPr/t` + overlay=0。
5. parse 用现有 `NodeText` 回读；Canonical 用 `CanonicalTitleSubtree` 校验。
6. 空标题不写；非法 XML/控制字符返回 `ErrInvalidArgument`。
7. 次坐标轴不单独写标题，避免重复。

## 后果

- 正向：类别/值轴标题可写可读；纯字段追加，不改变既有轴。
- 限制：不支持轴标题字体/旋转/富文本、次坐标轴独立标题。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 Quarter/Revenue。
