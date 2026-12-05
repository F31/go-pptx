## Context

AutoRoute 已能根据两个形状计算 xfrm；移动形状后可复用同一算法。

## Decisions

1. `SetShapePosition` 只改 xfrm off，不改尺寸。
2. 只支持顶层形状；目标用现有连接符目标查找。
3. 找到引用该形状的双端点连接符，用新矩形覆盖移动形状后重算。
4. 形状与所有受影响连接符在同一 ApplyPatches 事务提交。
5. 缺形状返回 ErrNotFound；缺 xfrm 返回结构错误。
6. 不做避障/站点精确锚定/旋转缩放。

## Non-goals

尺寸修改、旋转/缩放、避障折线、站点精确锚定、组合内目标。
