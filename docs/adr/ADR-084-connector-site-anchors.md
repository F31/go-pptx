# ADR-084: 连接符站点精确锚定

## 状态

已接受（2026-12-05，v2.4.2 开发中）。

## 决策

1. `ConnectorSpec.UseSites` 启用站点锚定；仅 `AutoRoute` 有效。
2. 支持 `rect` / `roundRect` 的 4 个站点与 `ellipse` 的 8 个站点。
3. 站点索引按 OOXML preset `cxnLst`：`rect` 为 top/left/bottom/right；`ellipse` 为 top/top-left/left/bottom-left/bottom/bottom-right/right/top-right。
4. 未知 preset、越界站点或未启用 `UseSites` 时回退到矩形边界锚定。
5. `SetShapePosition` 重路由前先判断当前连接符是否匹配站点路由，匹配则继续按站点锚定，避免移动后跳回边界锚点。
6. `AutoRoute` 仍输出标准 `a:prstGeom`，不写自定义几何。

## 暂缓：自动避障

实测 PowerPoint 16 拒收 `p:cxnSp` 内 `a:custGeom` 连接符（同一文件改回 `a:prstGeom` 即可打开），WPS 可接受。为避免跨客户端损坏，暂不写自定义几何连接符；自动避障留待客户端兼容方案确认。

## 后果

- 正向：矩形/椭圆连接符可按真实站点锚定，移动后保持一致。
- 限制：自动避障未实现；仅覆盖常见 preset 站点。
