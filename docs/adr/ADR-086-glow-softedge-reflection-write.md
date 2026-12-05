# ADR-086: 发光 / 柔边 / 倒影写入

## 状态

已接受（2026-12-05，v2.4.2 开发中）。

## 决策

1. 新增 `GlowSpec`、`SoftEdgeSpec`、`ReflectionSpec` 与对应 `Set*/Clear*` 方法。
2. 写 `a:effectLst/a:glow`、`a:softEdge`、`a:reflection`，复用 SetShadow 的“保留其它效果”逻辑。
3. glow 支持半径、颜色、alpha；softEdge 支持半径；reflection 支持模糊、起止透明度/位置、方向、淡化方向、对齐、rotWithShape。
4. 非法半径/alpha/位置/对齐/颜色返回 `ErrInvalidArgument`。
5. `effectDag` 与无 `p:spPr` 的形状继续拒绝。
6. 不写 innerShdw/fillOverlay/blur（a14）。

## 客户端注意

PowerPoint 16 在同一个 `a:effectLst` 同时存在 `outerShdw` 与 `glow` 时，重存可能只保留 `outerShdw`；分开到不同形状可稳定保留两者。WPS 12 两者均保留。

## 后果

- 正向：常用阴影/发光/柔边/倒影均可写读。
- 限制：效果组合受客户端归一化影响；未覆盖内阴影/填充覆盖/模糊。
