# go-pptx v2.4.4 发布说明

> v2.4.3 后的性能、资源安全与易用性硬化；无视觉/文件格式语义变更。

## 版本定位

v2.4.4 聚焦保存链路、不可信输入预算、深组合/图表解析成本，以及 Part 读取与保存计划诊断。保持 v2.4.x 既有调用语义不变。

## 性能

- **ZIP raw 直通支持 data descriptor**
  - Go `zip.Writer` 默认写 data descriptor（Flags bit3）的 media Part 现在可走 raw 直通。
  - 从中央目录取 CRC/尺寸，复制后复核实际压缩字节数。
  - 仍排除加密帧、XML/rels、exotic compression method。
- **组合形状遍历路径栈**
  - `walkGroup` 改为 `[]string` 段栈，只在生成 `NodePath` 时拼接一次。
  - 消除深层组合 O(depth²) 路径分配。
- **图表解析单次遍历**
  - 先收集 `plotArea` 图表组，再按主图类型分派 overlay。
  - 移除对 `plotArea` 的多轮重复扫描。

## 安全与资源预算

- **OPC 实际累计读取预算**
  - `Budget.MaxTotalBytes` 同时约束 ZIP 声明大小与实际解压累计读取量。
  - 超限返回 `ErrLimitExceeded`。
  - 原子计数，并发读取安全。

## 易用性

- **`PartBytesErr`**
  - 区分 `ErrNotFound` / `ErrInvalidArgument` / `ErrClosed` / 预算或 IO 错误。
  - `PartBytes` 保持 bool 兼容。
- **`ChartDataFromSpec` / `ChartSpecFromData`**
  - 图表新增配置与数据快照互转。
  - 切片复制，嵌套指针共享。
- **`TableShape.EffectiveCellStyles`**
  - 批量解析整表样式，样式库/环境/逻辑网格只加载一次。
- **`SaveReport` 写入统计**
  - `RawParts` / `StreamedParts` / `PatchedParts` / `NewParts`。
- 新增 area+line 可运行示例；README/README.zh 同步能力说明。

## 关键不变量 v2.4.3 → v2.4.4

| 项 | v2.4.3 | **v2.4.4** |
|---|---:|---:|
| 公共 API type 总数 | 221 | **221** |
| `// Stable:` 段落数 | 73 | **73** |
| Stable 符号数 | 96 | **96** |
| Stable 方法数 | 182 | **183** |
| 导出方法数 | 195 | **196** |
| 顶层函数数 | 41 | **44** |
| 错误哨兵数 | 17 | **17** |
| 常量数 | 164 | **164** |

## 验证

- `go test ./...`、`go test -tags=corpus ./...`、race、vet、gofmt、WASM/Windows 交叉构建通过。
- coverage gate PASSED：pptx **82.5%** / internal/opc **90.6%** / internal/chart **90.8%** / internal/ooxml **92.7%** / internal/document/geometry **90.7%** / internal/document/style **90.9%**。
- 无视觉/文件格式语义变更，沿用 v2.4.3 的 13 页 PowerPoint/WPS/LibreOffice 金样。

## 暂缓

- **原地保存**：源文件仍被惰性读取；跨平台安全替换与回滚语义未闭环，继续拒绝。
- **Context 签名统一**：纯内存形状/属性操作保持无 ctx，避免大规模破坏性变更。

以上决策见 `ADR-096`。
