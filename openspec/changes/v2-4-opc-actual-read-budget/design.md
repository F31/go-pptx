## Context

ZIP 中央目录的 UncompressedSize64 可被伪造；单 Part 上限不能约束跨 Part 总量。

## Decisions

1. Index 内维护 atomic.Int64。
2. 每个 Read 累加 n。
3. 超过 MaxTotalBytes 立即返回 ErrLimitExceeded。
4. 重复读取计入总读取量。

## Non-goals

压缩比阈值、EOCD 快速拒绝、全局并发/吞吐限流。
