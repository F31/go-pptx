# ADR-087: 内阴影与填充覆盖写入

## 状态

已接受（2026-12-05，v2.4.2 开发中）。

## 决策

1. 新增 `InnerShadowSpec`、`FillOverlaySpec` 与 `SetInnerShadow/SetFillOverlay/Clear*`。
2. `a:innerShdw` 支持 blurRad/dist/dir/颜色/alpha；无 algn。
3. `a:fillOverlay` 的颜色必须包在 `a:solidFill` 内；直接 `<a:srgbClr>` 会被 PowerPoint 拒收整包。
4. `fillOverlay@blend` 支持 over/mult/screen/darken/lighten。
5. 复用 effectLst upsert，保留其它效果；effectDag/无 spPr 继续拒绝。
6. 不写 a14 blur。

## 客户端注意

已修正 L3 中 fillOverlay 直接颜色导致 PowerPoint 拒收的问题；改为 `a:solidFill` 包裹后 PowerPoint/WPS 均可打开并保留。
