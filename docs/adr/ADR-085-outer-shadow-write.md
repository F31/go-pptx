# ADR-085: 形状外阴影写入

## 状态

已接受（2026-12-05，v2.4.2 开发中）。

## 决策

1. 新增 `ShadowSpec` 与 `shapeNode.SetShadow/ClearShadow`（对 AutoShape/Picture 等有 `p:spPr` 的形状可用）。
2. 写 `p:spPr/a:effectLst/a:outerShdw`；支持 `blurRad`、`dist`、`dir`、`algn`、颜色与 alpha。
3. 颜色为空默认黑色；alpha 未设置时省略。
4. 已存在 `a:effectLst` 时保留其它效果，仅替换/插入 `outerShdw`。
5. 存在 `a:effectDag` 时返回 `ErrUnsupportedEdit`；图表/表格等无 `p:spPr` 的形状同样拒绝。
6. 首版只写外阴影，不写 glow/softEdge/reflection。

## 后果

- 正向：常用阴影可直接写，读侧 `Effects()` 可回读。
- 限制：只支持外阴影；不做效果动画/主题效果引用。
- 验证：单元读回/保留其它效果/清理/非法参数零残留；三客户端 13 页金样。
