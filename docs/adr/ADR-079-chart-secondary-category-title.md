# ADR-079: 次类别轴标题

## 状态

已接受（2026-12-05，v2.4 第四十三批）。

## 决策

1. `SecondaryCategoryTitle` 非空时次 catAx 写 delete=0 与 title。
2. `SecondaryCategoryTitleRotation` 控制旋转 [-90,90]。
3. 复用共享字号/字体族，不新增次类别独立字体字段。
4. parse 第二个 catAx/dateAx 标题。
5. 无次轴却设置标题返回 ErrInvalidArgument。
6. 不做次类别轴刻度/标签格式。

## 后果

- 正向：双轴图可显式标注次级类别轴。
- 限制：次级类别标签可能与主轴重叠；无独立字体族。
- 验证：单元往返/Canonical；PPT/WPS/LibreOffice 重存保留 Right Cat。
