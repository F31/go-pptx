## Context

- Go `zip.Writer` 默认 data descriptor，旧 raw 门限导致 Tier 2 常失效。
- `walkGroup` 每层格式化完整路径，深组合 O(depth²)。
- `ParseChartSpace` 对 plotArea 多次扫描。
- `PartBytes` 的 bool 无法区分读取失败原因。

## Decisions

1. raw 使用中央目录 CRC/尺寸，复制后校验字节数。
2. 路径用 []string 段栈，仅在叶子拼字符串。
3. 图表先收集 plots，再按类型一次分派 overlay。
4. 新增 `PartBytesErr`，旧函数委托并保持 bool 语义。

## Non-goals

XML raw 直通、完整 chart DOM、渲染、并发模型调整。
