## Why

OLE 是生成类客户端最后一块结构性缺口。先支持“嵌入已存在的 OLE 复合文档 + 预览图”，可覆盖 Excel/Word 等常见对象，而不实现 OLE 负载生成/解析。

## What Changes

- 新增 `OLEObjectSpec` + `Slide.AddOLEObject(ctx, spec)`。
- 写 `p:graphicFrame` + `p:oleObj` + `p:embed` + `p:pic` 预览；OLE Part 与 slide rels/内容类型。
- `Data` 必须是目标 ProgID 的完整 OLE 复合文档；`Preview` 可选，缺省用 1x1 PNG。
- 校验空 Data/尺寸/ProgID；失败零残留。

本变更 **不包含** OLE 负载创建/解析、链接 OLE、激活控制、图标文件自定义、SmartArt。

## Capabilities

### New Capabilities

- `ole`: OLE 嵌入对象。

## Impact

- 公共 API：`OLEObjectSpec`、`Slide.AddOLEObject`。
- 内部：复用 media 计划、rels、editplan；新增 OLE part。
- 文档：ADR-058、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：负载必须有效；无预览时显示空白/1x1 placeholder。
