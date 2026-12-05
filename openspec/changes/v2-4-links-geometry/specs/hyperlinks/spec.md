## ADDED Requirements

### Requirement: Shapes and text runs can write hyperlinks
库 SHALL 提供形状与文本 Run 的超链接写侧，支持外部 URL 与内部页面跳转。外部 URL SHALL 只允许 http/https/mailto/tel；内部跳转 SHALL 解析到真实 slide Part 并写 `ppaction://hlinksldjump`。写入 SHALL 在同一 `editplan` 事务内完成 `a:hlinkClick` 与 slide rels。读回 SHALL 返回与写入一致的 URL/SlideID/tooltip。

#### Scenario: External URL round-trips
- **WHEN** 对 AutoShape 和 TextRun 写入 `https://example.com` 与 tooltip
- **THEN** XML 出现 `a:hlinkClick r:id="rIdN"` 与 `TargetMode="External"` 关系
- **AND** `Link()` 读回 URL 与 tooltip

#### Scenario: Internal slide jump round-trips
- **WHEN** 写入目标 SlideID
- **THEN** 关系类型为 slide，`a:hlinkClick` 带 `action="ppaction://hlinksldjump"`
- **AND** 读回目标 SlideID

### Requirement: Unsafe or invalid links are rejected
库 SHALL 拒绝 `javascript:`/`file:`/`vbscript:` 等非白名单协议、空目标、同时提供 URL 与 SlideID，以及不存在的 SlideID。拒绝时 SHALL NOT 写入 rels 或修改形状 XML。

#### Scenario: Script URL is rejected
- **WHEN** 请求 `javascript:alert(1)`
- **THEN** 返回 `ErrUnsupportedEdit`
- **AND** 形状 XML、rels 与 revision 不变
