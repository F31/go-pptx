## ADDED Requirements

### Requirement: Pictures support rectangle crop and explicit format matrix
`PictureSpec` SHALL 支持显式矩形裁剪（left/top/right/bottom，裁剪后 source rect 不越界），并 SHALL 写入 `a:srcRect`。写入格式矩阵 SHALL 包含 PNG、JPEG、GIF、BMP、TIFF、EMF、WMF、SVG（带 fallback）；不支持格式 SHALL 返回 `ErrUnsupportedFormat`。SHALL NOT 隐式重采样或改变原始像素；CMYK JPEG SHALL 产生诊断。

#### Scenario: Crop round-trips
- **WHEN** 对图片设置四向非零裁剪
- **THEN** XML 出现对应的 `a:srcRect`
- **AND** 重新打开后读回相同的裁剪值

#### Scenario: Supported and unsupported formats are explicit
- **WHEN** 插入 GIF/BMP/TIFF/EMF/WMF 或未知格式
- **THEN** 支持格式生成合法图片 Part 并可读回尺寸
- **AND** 未知格式返回 `ErrUnsupportedFormat` 且不产生残留 Part

### Requirement: SVG pictures use PNG fallback and safe storage
库 SHALL 提供 SVG 图片写入入口，要求调用方同时提供 PNG fallback；主 `a:blip` SHALL 指向 fallback，SVG 通过扩展关系引用。SVG SHALL 只存储、不解析、不执行；含 `script`、`foreignObject` 或外部 URL 引用的 SVG SHALL 被拒绝。SVG 大小 SHALL 受 `MaxSVGBytes` 约束；fallback 缺失或格式不符 SHALL 返回显式错误。

#### Scenario: SVG renders with fallback
- **WHEN** 插入合法 SVG + PNG fallback
- **THEN** 支持 SVG 的客户端显示矢量，不支持的客户端显示 PNG
- **AND** 包内存在 SVG 与 fallback 两个媒体 Part 及对应关系

#### Scenario: Unsafe SVG is rejected
- **WHEN** SVG 含脚本、foreignObject 或外部 URL
- **THEN** 返回 `ErrValidationFailed`
- **AND** 不创建 SVG/fallback 媒体 Part 或关系
