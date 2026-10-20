# ADR-031: 确定性保存（DETER-01）

- **状态**: Accepted（D1a 实施中；D1b 需求触发后再启动）
- **日期**: 2026-10-20
- **关联 ADR**: ADR-018（保存流式复制 / raw 直通）、ADR-024（raw 直通重复条目修复）、ADR-025（EMU 取整契约）
- **关联设计**: 《go-pptx 能力缺口补丁方案 V2.8-patch》DETER-01

## 上下文

pdf2pptx 对下游承诺「同一输入、同一配置、同一版本输出字节可复现」。当前保存层已按
PartName 排序输出条目，但还存在三类不确定性：

1. 新建/补丁条目的 ZIP 时间戳未固定；
2. docProps 的 `dcterms:modified` 在 Save/Write 前使用 `time.Now()`；
3. 未修改的非 XML Part 走 raw 直通，直接复制源 ZIP header 与压缩帧。

其中第 3 点是关键：`zip.Writer.CreateRaw` 不会像 `CreateHeader` 那样把
`FileHeader.Modified` 转成 DOS 时间，也不会处理 `Extra`；raw 帧的 Method 必须与源帧
一致，不能在不重新压缩的情况下改成 Store/Deflate。

## 决策

### D1a：元数据确定性 + 保源压缩

新增 `pptx.WithDeterministicSave(pptx.DeterministicSpec{FixedTime: ...})`，默认关闭：

- `FixedTime` 必须非零、UTC 转换后位于 ZIP DOS 可表示范围（1980-01-01 至 2107-12-31），
  否则返回 `ErrInvalidArgument`；
- 新建/补丁条目使用 `CreateHeader` 写入固定 `Modified`，压缩方式保持现有 Deflate；
- raw 条目使用 `SetModTime(FixedTime)` 固定 DOS 时间，剔除时间类 Extra（保留 zip64 等
  必要字段），**保留源 Method 与原始压缩帧**；
- 未修改但无法 raw 直通的条目走同一固定时间 header；
- docProps 中由库代管的 `dcterms:modified` 使用 `FixedTime`；调用方显式设置的
  `Modified` 保持原值；
- `SaveReport.Deterministic` 标明本次保存启用了确定性模式；
- 条目顺序继续按 PartName 字典序。

D1a 的承诺边界：**同一输入包字节 + 同一文档状态**。未修改 Part 保留源压缩方式，因此
同一逻辑文档若来自不同工具/不同压缩级别的源包，输出不保证一致。

### D1b：压缩规范化（需求触发）

仅当下游明确需要「跨来源打包一致」或「统一 Store/Deflate」时启动：

- 新增 `pptx.CompressionPreserveSource / CompressionStore / CompressionDeflate`；
- `PreserveSource` 保持 D1a 行为；
- `Store/Deflate` 禁用 raw 直通，全量解压并按统一方法重写；
- `Store` 的字节稳定性可跨 Go 版本承诺；`Deflate` 仅承诺同 Go 版本、同固定级别；
- 确定性模式的重压缩成本进入 perf smoke，不默认开启。

### D1c：编辑路径确定性（同批前置）

确定性保存只覆盖保存层。为使「同一输入 + 同一配置 + 同一版本」整体成立，所有会影响
文档状态的 map 早退选择必须改为确定性顺序：

- 媒体去重、版式来源等 `for range map` 早退循环按 PartName 排序；
- `SavePlan.Diagnostics` 按 `(Part, Code, Message)` 稳定排序；
- 增加「同一生成脚本重复执行，输出 SHA256 一致」的测试。

## D1b 触发评审（2026-10-20）

复核下游 `pdf2pptx` V1.3 设计文档：

- §12.1 的生成路径是「新建演示文稿」并设置尺寸/背景，不依赖外部模板包；
- §12.5 明确 ZIP 条目顺序、时间戳与压缩参数由 `WithDeterministicSave` 固定；
- 未发现「同一逻辑文档来自不同压缩源包」或「必须输出 Store」的需求。

由于 pdf2pptx 新建的条目全部由库写出，D1a 已固定其 Deflate 参数与时间戳；不存在
raw 源帧，因此 D1b 在其当前路径上不产生额外收益。结论：**D1b 保持 Deferred**。
重新触发条件：下游提交跨来源打包一致性用例，或明确要求 Store/固定 Deflate 级别。

## 后果

- 默认保存行为与性能不变；确定性模式仅做 header 规范化，不重压缩，性能接近现状；
- D1a 不能满足「统一压缩方式」的承诺，需在文档与 GoDoc 中明确；
- D1b 会带来媒体重压缩成本，因此保持独立、需求触发；
- 源包中未知 Extra 字段仍可能保留，D1a 只保证时间类元数据固定；D1b 才做完整规范化。

## 验收

- 同一输入连续保存 3 次、跨平台保存输出 SHA256 一致；
- raw 媒体条目的 DOS 时间等于 FixedTime，时间类 Extra 已剔除，Method 与源帧一致；
- docProps 的库代管 modified 等于 FixedTime，显式 Modified 不被覆盖；
- 生成脚本重复执行输出一致；
- `gofmt`、`go vet`、`go test`、WASM 构建与覆盖率门槛通过。
