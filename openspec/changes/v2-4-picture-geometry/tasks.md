## 1. 契约

- [x] 1.1 冻结 `PictureShape.SetCropGeometry` 签名
- [x] 1.2 新增 ADR-040
- [x] 1.3 更新 capability 与 API 金样计数

## 2. 实现

- [x] 2.1 实现 spPr 几何替换/插入与 xfrm 尺寸读取
- [x] 2.2 复用 custGeom 校验、预算与空路径重置
- [x] 2.3 增加往返、重置、非法路径零残留测试
- [x] 2.4 增加保存重开与 blipFill/ln 保留测试

## 3. 文档与验证

- [x] 3.1 更新 README、`docs/api-reference.md`、CHANGELOG
- [x] 3.2 更新 capability 与 API 金样
- [x] 3.3 运行 build/vet/gofmt/full test/race/coverage
- [x] 3.4 记录 PowerPoint/WPS/LibreOffice 图片几何金样
