# ADR-039: 连接符写侧

## 状态

已接受（2026-12-04，v2.4 第三批）。

## 背景

`p:cxnSp` 已有读侧分类，`LineSpec` 已有完整线条编码；生成流程图/架构图需要创建直线、折线、曲线连接符。

## 决策

1. `ConnectorSpec` 提供 `X/Y/Width/Height`、几何预设、`Line *LineSpec`、Name/AltText/IsDecorative。
2. 几何白名单：`line`、`straightConnector1`、`bentConnector2..5`、`curvedConnector2..5`；空值按 `line`。
3. `Line == nil` 时写 1pt 黑色实线，避免连接符不可见；显式线型复用 `buildLineFragment`。
4. 写 `p:cxnSp/p:nvCxnSpPr/p:spPr/a:xfrm/a:prstGeom + a:ln`，返回 `*OpaqueShape`（`ShapeConnector`）。
5. 宽高非负且不同时为零；失败不追加元素、revision 不变。
6. 不做 `stCxn`/`endCxn` 端点绑定、freeform 手势、组内连接符专用 API。

## 后果

- 正向：可生成基本连接符并复用线条样式；纯追加 API。
- 限制：未绑定端点，移动形状不会自动跟随；客户端主题可能规范化线型。
- 验证：单元往返/零残留；PowerPoint/WPS/LibreOffice 见 `client-compat-matrix-v2.4.md`。
