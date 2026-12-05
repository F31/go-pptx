## Context

图片几何在 OOXML 中是 `p:pic/p:spPr/a:custGeom`（与形状同一几何容器）；现有 `buildCustGeom` 已能生成路径片段，`Geometry()` 已能读回 custGeom。

## Decisions

1. **单一入口**：`PictureShape.SetCropGeometry(paths)`；非空写 `a:custGeom`，空切片写 `a:prstGeom prst="rect"` 作为重置。
2. **替换而非追加**：在 `p:spPr` 中查找现有 `a:prstGeom`/`a:custGeom` 并整体替换；无几何时插在 `a:xfrm` 之后、填充之前。
3. **尺寸来源**：从图片自身 `a:xfrm` 取 extCX/extCY 作为路径回退宽高；路径自带 `Width/Height` 时优先。
4. **预算与失败**：复用 `MaxCustomPaths`/`MaxCustomPathCommands`；无 `p:spPr`、自闭合 spPr、非法路径返回显式错误，失败 revision 不变。
5. **Non-goals**：alpha mask、图层、srcRect 语义变更、图表/OLE。
