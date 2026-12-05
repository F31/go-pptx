## Why

`AddCustomShape` 已能写任意路径，但调用方仍需自己算包围盒、平移坐标并拼 `GeomPath`。freeform 手势的剩余缺口是一个直接接收页面坐标点的入口。

## What Changes

- 新增 `FreeformSpec` + `Slide.AddFreeform`：接收页面 EMU 点序列，自动计算包围盒、平移到局部坐标，写 moveTo/lnTo/可选 close。
- 至少 2 个点、包围盒宽高 > 0；复用 `AddCustomShape` 的事务/预算/读回。
- 支持 Name/Text/AltText/IsDecorative。
- 失败零残留。

本变更 **不包含** 平滑曲线拟合、布尔运算、手势 UI、公式求值。

## Capabilities

### New Capabilities

- `freeform`: 页面坐标折线 freeform 便捷写入。

## Impact

- 公共 API：`FreeformSpec`、`Slide.AddFreeform`。
- 文档：ADR-049、README、`docs/api-reference.md`、`CHANGELOG.md`。
- 风险：只写直线段；曲线请用 `AddCustomShape` 的 bezier/arc。
