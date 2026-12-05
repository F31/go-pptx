# ADR-096: v2.4.4 性能与易用性硬化

## 状态

已接受（2026-12-05，v2.4.4 开发中）。

## 决策

1. **ZIP raw 直通支持 data descriptor**：从中央目录取 CRC/尺寸，允许 Flags bit3 的 media Part 走 raw；复制后复核实际压缩字节数。加密帧、exotic method、XML/rels 仍排除。
2. **组合形状路径栈**：`walkGroup` 改为段栈，只在生成 `NodePath` 时拼一次，消除深层组合 O(depth²) 分配。
3. **图表解析单次遍历**：先收集 plotArea 图表组，再按主图类型分派 overlay，避免对 plotArea 反复扫描。
4. **`PartBytesErr`**：新增返回 `error` 的 Part 读取桥，区分 ErrNotFound / ErrInvalidArgument / ErrClosed / 预算或 IO 错误；`PartBytes` 保持兼容。
5. **`ChartDataFromSpec` / `ChartSpecFromData`**：ChartSpec/ChartData 互转，减少双模型切换成本；切片复制，嵌套指针共享。
6. **`TableShape.EffectiveCellStyles`**：批量解析整表有效样式，样式库/环境/网格只加载一次。
7. **Context 约定**：可能触及媒体/工作簿/多步骤写入的入口保留 `context.Context`；纯内存形状/属性操作保持无 ctx，避免为一致性引入大规模签名破坏。
8. **原地保存**：继续拒绝源文件原位保存；源文件仍被惰性读取，安全替换需要额外的临时包/回滚设计，留待后续版本。
9. **保存计划统计**：`SaveReport` 增加 `RawParts` / `StreamedParts` / `PatchedParts` / `NewParts`；`SavePlan.WriteWithStats` 与 `SaveToFileWithStats` 提供底层计数，`Write`/`SaveToFile` 保持兼容。

## 非目标/暂缓

- 原地保存（需新的回滚与源句柄生命周期设计）。
- 为纯内存操作统一增加 ctx（大规模破坏性签名变更）。

## 后果

- 正向：媒体重保存 raw 命中率提升；深组合/图表解析分配下降；Part 读取错误可诊断。
- 兼容：`PartBytes` 行为不变；新增函数为追加式 API。
- 限制：raw 直通仍排除 XML/rels；实际压缩字节数不符时整次保存失败（不静默产出坏包）。
