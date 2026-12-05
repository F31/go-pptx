## Why

`MaxTotalBytes` 只校验 ZIP 声明大小，实际解压放大仍可绕过总预算。

## What Changes

- `Index` 原子累计实际读取字节。
- 超过 `MaxTotalBytes` 返回 `ErrLimitExceeded`。
- 单 Part 预算与总预算并行。

不包含：压缩比阈值、EOCD 预检、并发限制。

## Capabilities

### New Capabilities

- `opc-actual-read-budget`: OPC 实际累计读取预算。

## Impact

- 公共 API：无变化。
- 文档：ADR-095、CHANGELOG。
