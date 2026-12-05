## 1. 契约

- [x] 1.1 扩展 `PathCommand` 字段与 `CustomShapeSpec.Guides`
- [x] 1.2 新增 ADR-042 与 `MaxCustomGuides`
- [x] 1.3 更新 API/常量文档

## 2. 实现

- [x] 2.1 读侧解析 arcTo 属性
- [x] 2.2 写侧 arcTo 校验/编码
- [x] 2.3 写侧 gdLst 与 guide 校验/预算
- [x] 2.4 增加 arc/guide 往返与非法零残留测试

## 3. 验证

- [x] 3.1 更新 README/CHANGELOG/兼容矩阵
- [x] 3.2 运行 build/vet/gofmt/full test/race/coverage
- [x] 3.3 记录 PowerPoint/WPS/LibreOffice arc/guide 金样
