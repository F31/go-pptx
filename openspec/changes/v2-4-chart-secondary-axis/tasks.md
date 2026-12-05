## 1. 契约

- [x] 1.1 追加 `SecondaryAxis` 字段
- [x] 1.2 新增 ADR-053

## 2. 实现

- [x] 2.1 校验仅 bar+line+SecondaryAxis
- [x] 2.2 构建第二组 axId 与隐藏次类别轴/右侧次值轴
- [x] 2.3 解析推断 SecondaryAxis
- [x] 2.4 Canonical 支持 1/1 或 2/2 轴
- [x] 2.5 增加往返/非法组合测试

## 3. 验证

- [x] 3.1 更新 README/CHANGELOG/兼容矩阵
- [x] 3.2 运行 build/vet/gofmt/full test/race/coverage
- [x] 3.3 记录 PowerPoint/WPS/LibreOffice 金样
