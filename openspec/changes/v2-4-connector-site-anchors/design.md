## Context

OOXML preset 站点由 `cxnLst` 定义，常用形状站点顺序固定。

## Decisions

1. UseSites 只影响 AutoRoute。
2. rect/roundRect 站点：top/left/bottom/right。
3. ellipse 站点：top/top-left/left/bottom-left/bottom/bottom-right/right/top-right。
4. 未知/越界回退边界，不静默写错站点。
5. 重路由通过当前 xfrm 与站点路由匹配判断是否保持站点模式。
6. 不写 custGeom 连接符：PowerPoint 16 拒收。

## Non-goals

自动避障、任意 preset 站点、用户自定义连接点、多段连接符。
