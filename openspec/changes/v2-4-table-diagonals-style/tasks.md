## 1. 契约

- [x] 1.1 追加对角线字段
- [x] 1.2 追加 `StyleID`
- [x] 1.3 新增 ADR-083

## 2. 实现

- [x] 2.1 写 lnTlToBr/lnBlToTr
- [x] 2.2 写 tableStyleId 子元素
- [x] 2.3 GUID 校验与零残留
- [x] 2.4 读侧子元素/属性兼容
- [x] 2.5 EffectiveCellStyle 对角线

## 3. 验证

- [x] 3.1 CHANGELOG/兼容矩阵/缺口方案
- [x] 3.2 build/vet/gofmt/full test/race/coverage
- [x] 3.3 PowerPoint/WPS/LibreOffice 13 页金样
