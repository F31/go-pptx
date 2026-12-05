# ADR-059: 链接 OLE 对象

## 状态

已接受（2026-12-04，v2.4 第二十三批）。

## 决策

1. `OLEObjectSpec.Data` 与 `LinkTarget` 二选一；同时/都空报错。
2. 链接时 OLE 关系 TargetMode=External，OLE Part 不创建。
3. `p:oleObj` 写 `<p:link updateAutomatic="1"/>`；preview pic 保留。
4. rId 与 image rel 同一次 rels patch，唯一分配。
5. 不做链接更新策略/激活控制/负载解析。

## 后果

- 正向：链接 OLE 可用；纯字段追加。
- 限制：外部文件缺失时不可激活；路径由客户端解析。
- 验证：单元结构；PowerPoint/WPS 打开重存、LibreOffice PDF。
