## 1. 契约

- [x] 1.1 追加 `FreeformSpec.Tension`
- [x] 1.2 新增 ADR-051

## 2. 实现

- [x] 2.1 控制点缩放改为 (1-Tension)/6
- [x] 2.2 校验 [0,1]/NaN/Inf 零残留
- [x] 2.3 增加 Tension=1 与非法值测试

## 3. 验证

- [x] 3.1 更新 CHANGELOG/兼容矩阵
- [x] 3.2 运行 build/vet/gofmt/full test/race/coverage
- [x] 3.3 记录 PowerPoint/WPS/LibreOffice 金样
