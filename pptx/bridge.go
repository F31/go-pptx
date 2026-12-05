package pptx

// 本文件是 v2.0 门面 → 格式层的**只读桥**：让 internal 层能从
// *Presentation 读取 Part 原始字节，用于 internal/ooxml 的 schema 只读
// 投影（演进第 1 步长尾）。不参与任何写路径；保持 Part 字节恒等。
//
// 说明：这是包级函数而非方法，故不进入 api_surface 的方法黄金面。
// 签名一律使用本包的 PartName 别名（internal 类型对外部模块不可引用）。

// PartBytes 返回包内 Part 的原始字节（只读）。Part 不存在或读取失败时
// 返回 (nil, false)。明确只读：写路径不得通过此桥再写回。
//
// 需要区分「不存在 / 预算超限 / IO 失败」时用 PartBytesErr。
func PartBytes(p *Presentation, name PartName) ([]byte, bool) {
	b, err := PartBytesErr(p, name)
	if err != nil || len(b) == 0 {
		return nil, false
	}
	return b, true
}

// PartBytesErr 返回包内 Part 的原始字节（只读）及错误。
// 不存在返回 ErrNotFound，非法 Part 名返回 ErrInvalidArgument，
// 文档已关闭返回 ErrClosed；资源预算/IO 错误保留原始错误链。
func PartBytesErr(p *Presentation, name PartName) ([]byte, error) {
	if p == nil || name == "" || !name.Valid() {
		return nil, Annotate(ErrInvalidArgument, "PartBytes")
	}
	if p.closed {
		return nil, Annotate(ErrClosed, "PartBytes")
	}
	b, err := p.partBytes(name)
	if err != nil {
		return nil, Annotate(err, "PartBytes")
	}
	return b, nil
}

// MainPartBytes 返回主 Part（presentation.xml）原始字节（只读）。
// 主 Part 缺失或读取失败返回 (nil, false)。
func MainPartBytes(p *Presentation) ([]byte, bool) {
	if p == nil {
		return nil, false
	}
	return PartBytes(p, p.main)
}
