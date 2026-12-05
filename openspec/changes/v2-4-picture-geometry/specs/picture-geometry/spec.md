## ADDED Requirements

### Requirement: Pictures can use custom geometry clipping
库 SHALL 提供 `PictureShape.SetCropGeometry(paths []GeomPath)`，写 `p:pic/p:spPr/a:custGeom`。非空路径复用 `CustomShapeSpec` 校验与预算；空切片 SHALL 重置为 `a:prstGeom prst="rect"`。写入 SHALL 保留 `a:blipFill`/`a:ln` 等其它 `spPr` 子元素，失败零残留。

#### Scenario: Custom picture geometry round-trips
- **WHEN** 对图片写三角/贝塞尔路径
- **THEN** XML 出现 `p:pic` 下的 `a:custGeom`
- **AND** `Geometry()` 读回 `GeometryCustom` 与相同命令数

#### Scenario: Reset and invalid path
- **WHEN** 传入空路径
- **THEN** `a:custGeom` 被替换回 `a:prstGeom prst="rect"`
- **WHEN** 路径点数不匹配
- **THEN** 返回 `ErrInvalidArgument` 且图片 XML 不变
