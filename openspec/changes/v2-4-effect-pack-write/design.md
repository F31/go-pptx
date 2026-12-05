## Context

`a:effectLst` 可并列多个效果；颜色子元素支持 alpha。

## Decisions

1. 复用 `setEffect/clearEffect`，按 Local 名替换/删除。
2. glow 颜色默认黑色；reflection 使用千分比透明度/位置。
3. 参数越界统一 `ErrInvalidArgument`。
4. PowerPoint 同 effectLst 的 shadow+glow 可能只保留 shadow；文档提示分开使用。

## Non-goals

innerShdw、fillOverlay、blur、效果动画、主题效果引用。
