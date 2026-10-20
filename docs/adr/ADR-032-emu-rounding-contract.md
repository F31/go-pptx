# ADR-032: EMU 取整公开契约（UNIT-01）

- **状态**: Accepted（设计冻结；实现随 UNIT-01 推进）
- **日期**: 2026-10-20
- **关联 ADR**: ADR-015（API 稳定性分级）、ADR-031（确定性保存）
- **关联设计**: 《go-pptx 能力缺口补丁方案 V2.8-patch》UNIT-01

## 上下文

现有 `EMUFromInches` / `EMUFromPoints` 使用 `math.Round`，已被存量调用方依赖。V2.8
要求为 Spec API 提供浮点输入并统一取整规则；若直接改变既有 helper 的舍入语义，会让
`.5` 边界上的存量坐标发生静默漂移。

## 决策

### 新旧双轨

- `EMUFromInches` / `EMUFromPoints` 保持现有 `math.Round` 行为，并在 GoDoc 标注
  legacy；不得作为新 Pt API 的内部实现。
- 新增几何转换层：

```go
type PtRect struct{ X0, Y0, X1, Y1 float64 }

func (r PtRect) EMU() (Rect, error)
```

`PtInset` 随 TABLE-02 的边距写入引入；当前没有公开 Insets 消费者，先不建空抽象。

### 取整契约

1. 先完成整体几何变换（缩放、旋转后的 AABB），再取整；禁止逐级取整；
2. 使用 `math.RoundToEven` 至 1 EMU；
3. 先取整边界 `x0/x1`，再由边界推导尺寸 `W = x1 - x0`；
4. 半开区间 `[x0, x1)`，相邻元素允许共享边界值；
5. NaN/Inf、溢出、反向矩形显式返回错误；
6. 表格列宽/行高按累计边界转换，禁止逐列/逐行独立取整后求和；
7. 同一浮点输入在 386/amd64/arm64 等架构产生同一 EMU 输出，tie-case 进金样。

### API 冻结策略

新增 Pt 类型与 `Add*Pt` 方法为**稳定增量 API**，不采用不存在的「v0.x 受控变更」档位：

- 首批只铺 pdf2pptx 实际使用的入口（默认 TextBox / AutoShape / Picture，表格按需）；
- Chart / Video / Audio 等真实出现消费者后再追加；
- 每个 `Add*Pt` 只做转换并转调既有 `Add*`，不复制校验与写入逻辑。

## 后果

- 存量 EMU 坐标零回归；
- 新 Pt API 与旧 helper 的舍入规则不同，必须在文档中显式说明；
- 表格累计边界避免列宽求和不等外框；
- API 面按真实消费者分批增长，控制冻结成本。

## 验收

- tie-case、NaN/Inf、反向矩形、溢出测试；
- 10×10 共享边界矩形阵列与缩放网格三客户端无缝隙；
- 表格累计宽度总和等于外框；
- 跨架构一致性测试与 API surface 冻结清单更新。
