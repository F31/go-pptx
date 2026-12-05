# ADR-049: 页面坐标 freeform

## 状态

已接受（2026-12-04，v2.4 第十三批）。

## 背景

`AddCustomShape` 需要调用方自己算包围盒/平移坐标；真正的手势输入通常直接给页面 EMU 点。

## 决策

1. `FreeformSpec.Points []Point` 为页面坐标；至少 2 点，包围盒宽高 >0。
2. 自动计算 min/max，平移到局部坐标；首点 moveTo，其余 lnTo，Close 可选。
3. 直接复用 `AddCustomShape` 的校验/预算/单事务/读回。
4. 零宽高（线/点）拒绝；线用连接符，曲线/圆弧用 AddCustomShape。
5. 不做平滑拟合/布尔运算/手势 UI。

## 后果

- 正向：调用方无需手工包围盒/平移；纯追加 API。
- 限制：仅直线段；曲线用 AddCustomShape。
- 验证：单元三角形往返/退化零残留；PowerPoint/WPS/LibreOffice 打开重存。
