## 1. 基线与契约

- [x] 1.1 复核 V2.7 / V2.8.1 中本变更涉及的既有决策，记录与 `ADR-015` / `ADR-030` / `ADR-031` 的关系
- [x] 1.2 冻结新增公共 API 名称与签名（`AddSlideWithPlaceholders`、`SlideSize`、`WithSlideSize`、`NewBatch`、`Batch.Add*`、`Batch.Commit`）
- [x] 1.3 新增 ADR 记录“标准版式内置、占位符克隆显式入口、Batch 范围与尺寸仅创建期设置”三项决策
- [x] 1.4 更新 `pptx/api_surface_test.go` 的预期计数与新 Stable/Experimental 标注

## 2. 标准版式

- [x] 2.1 在 `pptx/template.go` 生成 Blank、Title Slide、Title and Content、Two Content 四个 slideLayout Part
- [x] 2.2 补齐各版式的 `p:sldLayoutIdLst` ID、layout rels、master rels 与 `[Content_Types].xml` override
- [x] 2.3 为每个版式写入稳定名称与 `p:ph type/idx` 占位符元数据
- [x] 2.4 增加模板加载与保存往返测试，断言 `Presentation.Layouts()` 的名称、数量与顺序稳定
- [x] 2.5 增加四版式在 `AddSlide` 后可正常打开、空页/占位符继承不报修复提示的测试

## 3. 占位符克隆

- [x] 3.1 实现 `Presentation.AddSlideWithPlaceholders(layout)`，保持现有 `AddSlide` 行为不变
- [x] 3.2 实现版式 spTree 扫描与可克隆占位符筛选，排除 date、footer、slide number
- [x] 3.3 克隆时保留 `p:ph type/idx`、清空 txBody、保持 z-order，并使用 `allocShapeID()` 分配新 ID
- [x] 3.4 用单次 `editplan` 事务提交新页与克隆形状，失败时零残留
- [x] 3.5 增加 title/body 写入→保存→重开→读回的往返测试
- [x] 3.6 增加 latent 占位符不克隆、ID 不复用、重复 ID 诊断的回归测试
- [x] 3.7 增加标准版式占位符在 PowerPoint/WPS/LibreOffice 的金样记录（至少 Title and Content）

## 4. 幻灯片尺寸

- [x] 4.1 实现 `Presentation.SlideSize()` 读取 `p:sldSz`，缺省/非法时返回现有 16:9 回退并带诊断
- [x] 4.2 实现 `New(WithSlideSize(...))`，写入 `cx` / `cy` 与 `type`
- [x] 4.3 实现 914400–51206400 EMU 范围校验、NaN/Inf/反向尺寸拒绝
- [x] 4.4 实现已有页面后改尺寸的显式拒绝路径
- [x] 4.5 增加默认 16:9、4:3、A4 横竖、自定义尺寸的读写往返测试
- [x] 4.6 增加尺寸越界与已有页面拒绝的错误断言测试

## 5. 批量构建

- [x] 5.1 实现 `Slide.NewBatch()` 与 `Batch.AddTextBox` / `AddAutoShape` / `AddTable`
- [x] 5.2 Batch 内预分配形状 ID 与名称，保持调用顺序即 z-order
- [x] 5.3 实现 `Batch.Commit()` 的单次 `ApplyPatches` 与单次 revision 提交
- [x] 5.4 实现逐项校验与错误定位（带 batch 索引），失败丢弃整批并保持文档不变
- [x] 5.5 增加 100 个混合形状、1000 个文本框的顺序、内容、ID 唯一性测试
- [x] 5.6 增加非法项导致零残留与 revision 不递增的测试
- [x] 5.7 增加 `BenchmarkBatchAddTextBox/1000` 与 `/5000`，记录耗时/分配并纳入性能门禁报告

## 6. 创建侧富文本

- [x] 6.1 扩展 `TextBoxSpec`：insets、anchor、wrap、autofit、vert 等可选 body 属性
- [x] 6.2 在创建路径显式写入 `a:bodyPr`，复用既有 `BodyProps` 读回逻辑
- [x] 6.3 扩展 `ParagraphSpec`：对齐、缩进、行距、段前/段后、level、基础 bullet
- [x] 6.4 扩展 `ParagraphSpec` 支持多 `RunSpec`，每个 Run 独立 `FontStyle`
- [x] 6.5 增加非法控制字符过滤与未知 bullet/格式的显式错误
- [x] 6.6 增加 body 属性、段落属性、多 Run 的创建→读回→保存→重开测试
- [x] 6.7 增加非法 body 值、未知 bullet、控制字符的错误测试

## 7. capability 与文档

- [x] 7.1 在 `pptx/capability.go` 追加/更新 `slide.placeholders`、`slide.size`、`bulk.shape`、`text.authoring` 特性项
- [x] 7.2 运行 `go run ./scripts/gen/apidoc --out docs/api-reference.md` 重新生成 API 参考
- [x] 7.3 同步 `README.md` / `README.zh.md` 的 API 计数与生成能力描述
- [x] 7.4 更新 `CHANGELOG.md`，新增 `docs/RELEASE-NOTES-v2.2.0.md`
- [x] 7.5 在 `docs/architecture-current.md` 记录新增标准版式与 Batch 写路径

## 8. 验证与发布门禁

- [x] 8.1 `go build ./...`、`go vet ./...`、`gofmt -l .` 干净
- [x] 8.2 `go test ./...` 与 `go test -tags=corpus ./...` 全过
- [x] 8.3 `go test -race ./pptx ./internal/opc` 通过
- [x] 8.4 `bash scripts/coverage/gate.sh` 通过且不降低既有包覆盖率
- [x] 8.5 `go test -run 'TestAPIFrozen|TestErrorSentinels|TestNoBuildConstraints' ./pptx/` 通过
- [x] 8.6 批量基准达到近线性目标，记录 1k/5k 对比结果
- [x] 8.7 js/wasm、wasip1/wasm、linux/darwin arm64、windows amd64 交叉构建通过
- [x] 8.8 三客户端（PowerPoint/WPS/LibreOffice）打开标准版式与克隆占位符文件无修复提示，截图归档
- [x] 8.9 B1 字节保真测试保持通过，未修改 Part 的 SHA256 与源文件一致
- [x] 8.10 确认 `openspec validate v2-2-generation-baseline --strict` 通过后再进入实现
