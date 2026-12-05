## Context

`p:oleObj` 有 showAsIcon 属性；`p:link` 有 updateAutomatic。

## Decisions

1. `ShowAsIcon` 写 showAsIcon=1，嵌入/链接均可用。
2. `LinkManualUpdate` 仅链接对象；写 updateAutomatic=0。
3. 嵌入 + LinkManualUpdate 返回 ErrInvalidArgument。
4. 默认仍为自动更新（updateAutomatic=1）。
5. 不创建图标文件；仍用预览图。

## Non-goals

自定义图标文件、激活动作、嵌入负载解析、链接目标可用性校验。
