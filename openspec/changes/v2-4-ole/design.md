## Context

参考 PowerPoint 输出：`p:oleObj` 含 `p:embed` 与 `p:pic` Fallback；OLE 关系指向 embeddings Part，预览图走 image 关系。

## Decisions

1. `AddOLEObject` 写入 graphicFrame、oleObj、embed 与 preview pic。
2. OLE Part 扩展按 ProgID：Excel→.xls、Word→.doc、PowerPoint→.ppt，其他 .bin；内容类型对应。
3. Preview 可选；缺省 1x1 PNG，尺寸用 oleObj imgW/imgH 拉伸。
4. OLE/image rels 在同一个 rels patch 中分配唯一 rId；OLE Part 与 slide patch 同事务。
5. 不生成/解析 OLE 负载；调用方提供有效复合文档。

## Non-goals

OLE 负载创建/解析、链接 OLE、激活控制、图标自定义、SmartArt。
