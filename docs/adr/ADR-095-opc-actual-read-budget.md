# ADR-095: OPC 实际累计读取预算

## 状态

已接受（2026-12-05，v2.4.4 开发中）。

## 决策

1. `Index` 增加原子累计读取计数 `readTotal`。
2. `countedReadCloser` 在每次 `Read` 后累计实际解压字节；超过 `Budget.MaxTotalBytes` 返回 `ErrLimitExceeded`。
3. 该预算与单 Part 的 `MaxXMLBytes` / `MaxMediaBytes` 并行生效。
4. 累计范围是单个 `Index` 生命周期；同一 Part 重复读取也计入总读取量。
5. 计数使用 `sync/atomic`，并发读取安全。

## 后果

- 正向：不再只依赖 ZIP 头部声明大小；实际解压放大可被总预算截断。
- 限制：重复读取会消耗预算；需要更高上限时显式配置 `MaxTotalBytes`。
