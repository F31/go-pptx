# ADR-058: OLE 嵌入对象

## 状态

已接受（2026-12-04，v2.4 第二十二批）。

## 背景

OLE 是生成类客户端最后一块结构性缺口；先支持嵌入已有 OLE 复合文档与预览图。

## 决策

1. `AddOLEObject(ctx, OLEObjectSpec)` 写 `p:graphicFrame` + `p:oleObj` + `p:embed` + `p:pic`。
2. OLE Part 扩展按 ProgID：Excel→.xls、Word→.doc、PowerPoint→.ppt，其他 .bin；内容类型对应。
3. Preview 可选；缺省 1x1 PNG，`imgW/imgH` 用形状尺寸。
4. OLE/image rels 同一次 rels patch，rId 唯一；OLE Part 与 slide patch 同事务。
5. 不创建/解析 OLE 负载；调用方提供有效复合文档。
6. 不做链接 OLE/激活控制/图标文件自定义。

## 后果

- 正向：可嵌入 .xls/.doc 等已有对象；PPT/WPS/LibreOffice 可打开/重存。
- 限制：负载必须有效；默认预览为 1x1 placeholder。
- 验证：单元结构/零残留；PowerPoint/WPS 打开重存、LibreOffice PDF。
