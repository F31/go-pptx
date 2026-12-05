## 1. 基线与契约

- [x] 1.1 冻结 `LinkSpec` / `CustomShapeSpec` / `AddCustomShape` / `SetLink` / `Link` 签名
- [x] 1.2 新增 ADR-037：超链接白名单、内部跳转关系与 custGeom 子集
- [x] 1.3 更新 capability 与 API 金样计数
- [x] 1.4 记录 `MaxCustomPaths` / `MaxCustomPathCommands` 预算

## 2. 超链接

- [x] 2.1 实现 `LinkSpec` 校验与外部协议白名单
- [x] 2.2 实现 slide rels 复用/分配与 `a:hlinkClick` 写入
- [x] 2.3 实现 AutoShape/PictureShape/TextRun 的 `SetLink`/`Link`
- [x] 2.4 增加外部 URL、内部跳转、tooltip、覆盖已有链接测试
- [x] 2.5 增加非法协议/空目标/不存在 SlideID 的零残留测试

## 3. 自定义几何

- [x] 3.1 实现 `CustomShapeSpec` 与路径/命令校验
- [x] 3.2 实现 `AddCustomShape` 的 custGeom XML 与事务提交
- [x] 3.3 增加 moveTo/lnTo/cubicBezTo/quadBezTo/close 往返测试
- [x] 3.4 增加未知命令/点数不匹配/超预算零残留测试

## 4. 文档与验证

- [x] 4.1 更新 README、`docs/api-reference.md`、CHANGELOG
- [x] 4.2 更新 capability manifest 与 API 金样
- [x] 4.3 运行 build/vet/gofmt/full test/race/coverage
- [x] 4.4 记录 PowerPoint/WPS/LibreOffice 超链接与 custGeom 金样（OPEN/SAVE=ok；LibreOffice PDF ok）
