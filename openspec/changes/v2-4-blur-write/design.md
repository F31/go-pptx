## Context

`a:blur` 属于 effectLst，字段为 rad/grow。

## Decisions

1. 复用 setEffect/clearEffect。
2. 读侧设为 EffectBlur，radius 存 BlurRadius，grow 存 Grow。
3. 负半径拒绝。
4. grow 可写但不保证客户端重存保留。

## Non-goals

effectDag、效果动画、grow 跨客户端保真。
