## ADDED Requirements

### Requirement: Shapes can write solid and gradient fills
库 SHALL 提供显式 `FillSpec` 写侧，支持 none、solid、linear gradient、path gradient 与 alpha；SHALL 适用于具有 `a:spPr` 的顶层形状（AutoShape/TextBox 等）。颜色 SHALL 支持 `ColorSpec`（sRGB 或 scheme）与独立 alpha；色标 SHALL 为 2–N 个、位置递增且在 0–100000。读回 SHALL 与既有 `Fill()`/`FillInfo` 一致。pattern fill、effect 与图片填充 SHALL 显式返回 `ErrUnsupportedEdit`。

#### Scenario: Solid and gradient fills round-trip
- **WHEN** 对 AutoShape 写入纯色和线性渐变（多色标含 alpha）
- **THEN** XML 出现对应 `a:solidFill` / `a:gradFill` 与 `a:alpha`
- **AND** `Fill()` 读回相同 Kind、颜色、色标位置与透明度

#### Scenario: Invalid gradient is rejected
- **WHEN** 色标少于 2 个、位置越界或不递增
- **THEN** 写入返回 `ErrInvalidArgument`
- **AND** 形状 XML 与文档 revision 保持不变

### Requirement: Shapes can write complete line styles
库 SHALL 提供显式 `LineSpec` 写侧，支持 width、Line fill（复用 `FillSpec`）、preset/custom dash、cap、join（含 miter limit）、head/tail arrow。线宽与 dash/cap/join SHALL 按规范范围校验；未知 enum 或越界值 SHALL 返回显式错误。读回 SHALL 与既有 `Line()`/`LineStyle` 一致。SHALL NOT 自动修改零宽线的最小可见宽度。

#### Scenario: Dashes, caps, joins, arrows round-trip
- **WHEN** 写入虚线、圆端点、圆连接与头尾箭头
- **THEN** `a:ln` 中出现 `a:prstDash`/`a:custDash`、`cap`、`a:round`、`a:headEnd`/`a:tailEnd`
- **AND** `Line()` 读回对应的 dash/cap/join/arrow 值

#### Scenario: Unsupported line value fails explicitly
- **WHEN** 请求未知 dash/arrow enum 或负数线宽
- **THEN** 返回 `ErrInvalidArgument` 或 `ErrUnsupportedEdit`
- **AND** 原形状不被修改
