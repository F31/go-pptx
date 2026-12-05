## Context

组合图已有两个 plot；次坐标轴需要第二组 axId 与额外两个轴元素。

## Decisions

1. `SecondaryAxis` 仅允许 bar+line；否则 ErrInvalidArgument。
2. 次轴 ID 固定为 catAxID+2 / valAxID+2（与主轴成对且不冲突）。
3. 次类别轴隐藏（delete=1），次值轴 axPos=r、crossAx 指向次类别轴。
4. Parse 以 plotArea 中 valAx 数量==2 推断 SecondaryAxis。
5. Canonical 允许 1/1 轴（共享）或 2/2 轴（次轴），各 plot 仍 2 个 axId。
6. 不做次轴独立样式/标题/多线多轴。

## Non-goals

次轴独立样式/标题、多线多轴、其他组合图、OLE/SmartArt。
