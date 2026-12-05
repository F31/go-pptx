# ADR-089: 面积图 + 折线组合

## 状态

已接受（2026-12-05，v2.4.3 开发中）。

## 决策

1. 允许 `ChartArea` 主图使用 `LineSeries` 叠加折线层。
2. `SecondaryAxis` 扩展为支持 `area+line`（原 bar+line / line+line 不变）。
3. 折线层复用 `writeSer`，索引接在主面积系列之后。
4. 读侧把 area 图后的 `c:lineChart` 解析为 `LineSeries`，并按 axId 判断次轴。
5. canonical 白名单允许 `areaChart + lineChart` 两图组合。

## 后果

- 正向：面积+折线组合可写、可读、可 SetData 往返。
- 限制：仅 area 主图 + line 叠加；不支持 scatter+line、area+bar 等其它组合。
