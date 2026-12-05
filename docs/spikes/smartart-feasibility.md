# SmartArt 可行性 Spike（v2.4.1 后）

## 结论

**暂缓 SmartArt 写入实现**。最小写侧原型预计 3–5 人日，读/编辑再加 10 人日以上；主要成本不在 dataModel，而在 layout/style/colors/drawing 模板、客户端重算与模板授权。

建议 v2.5 仅在满足以下条件时立项：

1. 明确只支持 1 个布局（基础列表）且只写不读。
2. 接受 PowerPoint/WPS 可能重写或忽略缓存 drawing。
3. 提供可再分发的 layout/quickStyle/colors 模板，或确认可自行生成。
4. 先做 1 页 PPT/WPS/LibreOffice 三客户端原型，再决定是否继续。

## 参考包结构

`smartart-ref.pptx` 中一个 SmartArt 需要：

- 1 个 `p:graphicFrame`，`a:graphicData@uri=.../diagram`，内含 `dgm:relIds r:dm/r:lo/r:qs/r:cs`。
- 5 个 Part：
  - `ppt/diagrams/data1.xml`（diagramData）
  - `ppt/diagrams/layout1.xml`（diagramLayout）
  - `ppt/diagrams/quickStyle1.xml`（diagramStyle）
  - `ppt/diagrams/colors1.xml`（diagramColors）
  - `ppt/diagrams/drawing1.xml`（ms diagramDrawing）
- 5 条 slide rels + 5 条 Content_Types Override。
- 参考 data1：26 个 `dgm:pt`、20 个 `dgm:cxn`，5 个可见节点；类型含 `doc/parTrans/pres/sibTrans`。

## 主要风险

- **模板授权**：参考 layout/style/colors/drawing 由 Office 生成，不能直接内嵌到库。
- **drawing 缓存**：省略 drawing1 是否能由 PowerPoint/WPS 重建未知；保留则需按节点数生成缓存几何。
- **客户端重写**：PowerPoint/WPS 对 SmartArt 的规范化强，写入后可能重排/重写全部 Part。
- **ID 稳定性**：modelId/cxnId 需稳定 GUID；不能每次保存变化。
- **布局泛化**：一个布局相对可控；多布局/层级/图片填充迅速膨胀。

## 最小原型范围（若立项）

- 单一基础列表布局，N 个文本节点。
- 固定 layout/quickStyle/colors 模板。
- 只写不读；不提供 SetData/节点编辑。
- 生成 data1 + graphicFrame + rels + content types。
- 先验证：无 drawing1、单 drawing1、固定 drawing1 三种策略。
- 验收：PowerPoint/WPS 打开不报修复、重存后仍可显示；LibreOffice PDF 不崩溃。

## 建议替代顺序

1. 公式求值（自包含、无模板授权问题）。
2. 最小二乘曲线拟合（算法自包含）。
3. SmartArt 单布局写侧（需模板/授权决策）。
