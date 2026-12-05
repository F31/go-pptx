## Why

嵌入 OLE 已支持；链接 OLE 可让对象数据留在外部文件，适合共享路径场景。

## What Changes

- `OLEObjectSpec` 追加 `LinkTarget string`：非空时创建外部 OLE 链接，Data 必须为空。
- 写 `<p:link updateAutomatic="1"/>` 与外部 `TargetMode="External"` 关系；不创建 embeddings Part。
- 保留 preview pic、唯一 rId、单事务。
- 失败零残留。

本变更 **不包含** 链接更新策略配置、激活控制、OLE 负载解析、SmartArt。

## Capabilities

### New Capabilities

- `ole-link`: 链接 OLE 对象。

## Impact

- 公共 API：`OLEObjectSpec.LinkTarget` 字段。
- 文档：ADR-059、README、CHANGELOG、兼容矩阵。
- 风险：目标路径由客户端解析；外部文件缺失时对象不可激活。
