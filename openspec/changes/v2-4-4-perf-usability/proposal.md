## Why

发布后仍存在 raw 直通命中率低、深组合路径分配、图表重复扫描与 Part 读取错误不可诊断的问题。

## What Changes

- ZIP raw 支持 data descriptor。
- 组合形状路径栈化。
- 图表 plotArea 单次遍历。
- 新增 `PartBytesErr`。
- 新增图表双模型互转与整表样式批量解析。

不包含：XML raw 直通、完整对象模型、渲染。

## Capabilities

### New Capabilities

- `perf-usability`: v2.4.4 性能与易用性硬化。

## Impact

- 公共 API：新增 `PartBytesErr`（顶层函数 42）。
- 内部：`internal/opc`、`internal/ooxml`、`internal/chart`。
- 文档：ADR-096、CHANGELOG、API reference。
