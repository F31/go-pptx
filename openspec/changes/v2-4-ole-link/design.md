## Context

OLE 已支持 embed；链接 OLE 使用外部关系与 `p:link` 元素。

## Decisions

1. `Data` 与 `LinkTarget` 二选一。
2. 链接时 OLE 关系 TargetMode=External，OLE Part 不创建。
3. `p:oleObj` 内写 `<p:link updateAutomatic="1"/>`，其余 preview pic 不变。
4. rId 仍与 image rel 同一 rels patch 分配。
5. 不做链接更新策略/激活控制。

## Non-goals

链接更新策略、激活控制、OLE 负载解析、SmartArt。
