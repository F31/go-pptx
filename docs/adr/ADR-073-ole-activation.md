# ADR-073: OLE 图标与链接更新策略

## 状态

已接受（2026-12-05，v2.4 第三十七批）。

## 决策

1. `OLEObjectSpec.ShowAsIcon` 写 `p:oleObj@showAsIcon=1`。
2. `LinkManualUpdate` 仅用于链接对象；写 `p:link@updateAutomatic=0`。
3. 嵌入对象使用 `LinkManualUpdate` 返回 `ErrInvalidArgument`。
4. 默认链接仍写 `updateAutomatic=1`。
5. 不创建图标文件；预览图继续作为图标/缩略图。
6. 客户端可能省略 `updateAutomatic="0"`（schema 默认 false），语义不变。

## 后果

- 正向：可显示图标、可关闭链接自动更新。
- 限制：无自定义图标文件、无激活动作、不解析嵌入负载。
- 验证：单元结构测试；PPT/WPS 重存保留 showAsIcon，manual link 语义保留。
