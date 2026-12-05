## 1. 契约

- [x] 1.1 冻结 `GroupSpec` / `Slide.AddGroup` / `GroupShape.Ungroup` 签名
- [x] 1.2 新增 ADR-038：组片段拼装、恒等映射与失败边界
- [x] 1.3 更新 capability 与 API 金样计数

## 2. 组合

- [x] 2.1 实现选中形状按文档序、ID 去重与存在性校验
- [x] 2.2 实现并集世界 AABB 与 `p:grpSp` 片段拼装
- [x] 2.3 实现 spTree 替换/删除单事务与 `GroupShape` 句柄
- [x] 2.4 增加组合后 Children/Bounds/z-order 与保存重开测试
- [x] 2.5 增加重复/不存在/零尺寸零残留测试

## 3. 解散

- [x] 3.1 实现 `GroupShape.Ungroup` 原位还原
- [x] 3.2 增加 Ungroup 后顶层形状/ID/z-order 测试

## 4. 文档与验证

- [x] 4.1 更新 README、`docs/api-reference.md`、CHANGELOG
- [x] 4.2 更新 capability 与 API 金样
- [x] 4.3 运行 build/vet/gofmt/full test/race/coverage
- [x] 4.4 记录 PowerPoint/WPS/LibreOffice 组合金样
