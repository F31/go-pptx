# ADR-066: 图表轴标题旋转

## 状态

已接受（2026-12-05，v2.4 第三十批）。

## 决策

1. `CategoryTitleRotation` 只作用于类别轴；`ValueTitleRotation` 只作用于值轴。
2. 单位度，范围 [-90,90]；写 `a:bodyPr@rot = 度*60000`。
3. 0 不写 rot，保持客户端默认。
4. 散点/气泡 X 轴用 CategoryTitleRotation，Y 轴用 ValueTitleRotation。
5. 解析 bodyPr@rot / 60000 回读。
6. 越界返回 `ErrInvalidArgument`。

## 后果

- 正向：值轴标题可 -90° 竖排，类别/值轴可独立旋转。
- 限制：不支持任意富文本、独立字号/字体族。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 -5400000。
