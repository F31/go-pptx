## Context

次 catAx 默认 delete=1；title 已支持。显示次级类别轴只需 delete=0 + title。

## Decisions

1. `SecondaryCategoryTitle` 非空时次 catAx 写 delete=0 与 title。
2. `SecondaryCategoryTitleRotation` 控制旋转 [-90,90]。
3. 复用共享字号/字体族，不新增次类别独立字体字段。
4. parse 第二个 catAx/dateAx 标题。
5. 无次轴却设置标题返回 ErrInvalidArgument。
6. 不做次类别轴刻度/标签格式。

## Non-goals

次类别轴刻度/标签格式、独立字体族、多级次轴。
