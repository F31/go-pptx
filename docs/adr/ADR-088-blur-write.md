# ADR-088: 模糊效果写入

## 状态

已接受（2026-12-05，v2.4.2 开发中）。

## 决策

1. 新增 `BlurSpec` 与 `SetBlur/ClearBlur`。
2. 写 `a:effectLst/a:blur rad="..." grow="1"`。
3. 读侧将 `a:blur` 从 unknown 改为 `EffectBlur`，解析 radius/grow。
4. 复用 effectLst upsert，保留其它效果。
5. 负半径返回 `ErrInvalidArgument`。

## 客户端注意

PowerPoint 16 与 WPS 12 均保留 `a:blur@rad`，但重存会丢弃 `grow="1"`；视觉上仍按默认不扩展边界处理。

## 后果

- 正向：七类常用效果均可写读。
- 限制：`grow` 在重存后不保证保留；effectDag/无 spPr 仍拒绝。
