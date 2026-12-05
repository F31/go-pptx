## Context

连接符已有 stCxn/endCxn；创建时可由绑定目标推导 xfrm。

## Decisions

1. AutoRoute 必须同时有 StartShapeID/EndShapeID。
2. 取两形状中心连线与各自矩形边界的交点作为起止点。
3. 用两点包围盒写 a:off/a:ext；方向由 flipH/flipV 表达。
4. 同中心时退化为 1×1 框。
5. 仅支持顶层绑定目标（沿用现有绑定校验）。
6. 不实现移动后重路由或避障。

## Non-goals

移动后自动重路由、避障折线、连接站点精确锚定、组合内目标。
