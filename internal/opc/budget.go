package opc

// Budget 是处理不可信 PPTX 时的资源预算（方案 §13）。
//
// 阈值可配置；任意字段为 0 时表示未配置，Scan 会回退到默认初值
// （默认初值是"可调整工程初值"，须以实际语料确定服务默认值，方案 §13）。
// 注意：0 不代表"无限"——需要收紧限制时显式给正值。
type Budget struct {
	// MaxEntries 限制 ZIP 条目总数（含目录条目）。
	MaxEntries int
	// MaxXMLBytes 限制单个 XML Part 解压后的上限（单 XML 32 MiB 初值）。
	MaxXMLBytes int64
	// MaxMediaBytes 限制单个非 XML Part（媒体等）解压后的上限。
	MaxMediaBytes int64
	// MaxTotalBytes 同时限制全部条目声明的解压大小总和与实际累计读取量
	// （总解压 1 GiB 初值）；实际读取按 Index 生命周期累计。
	MaxTotalBytes int64
	//
	// 深度限制不在这里：XML 嵌套深度由解析侧统一承担——自研扫描器
	// internal/xmlstore 用 IndexOptions.MaxDepth（默认 DefaultMaxDepth=256，
	// 超限返回 ErrDepthLimit），ECMA schema 投影走 encoding/xml（其自身限制
	// 约 10000 层）。本结构曾提供 MaxXMLDepth 字段，但没有任何解析器消费它，
	// 属于"设了却不生效"的假旋钮，故移除；真实限制以解析侧为准。
}

const (
	defaultMaxEntries    = 10_000
	defaultMaxXMLBytes   = int64(32 << 20) // 32 MiB
	defaultMaxMediaBytes = int64(512 << 20)
	defaultMaxTotalBytes = int64(1 << 30) // 1 GiB
)

// DefaultBudget 返回方案 §13 建议的起始预算。
//
// 注意：深度限制不在预算内（见 Budget 注释），由 internal/xmlstore 与
// encoding/xml 各自承担。
func DefaultBudget() Budget {
	return Budget{
		MaxEntries:    defaultMaxEntries,
		MaxXMLBytes:   defaultMaxXMLBytes,
		MaxMediaBytes: defaultMaxMediaBytes,
		MaxTotalBytes: defaultMaxTotalBytes,
	}
}

// normalize 将未配置（<=0）字段回退到默认初值。
func (b Budget) normalize() Budget {
	d := DefaultBudget()
	if b.MaxEntries <= 0 {
		b.MaxEntries = d.MaxEntries
	}
	if b.MaxXMLBytes <= 0 {
		b.MaxXMLBytes = d.MaxXMLBytes
	}
	if b.MaxMediaBytes <= 0 {
		b.MaxMediaBytes = d.MaxMediaBytes
	}
	if b.MaxTotalBytes <= 0 {
		b.MaxTotalBytes = d.MaxTotalBytes
	}
	return b
}

// partLimit 返回给定条目适用的单 Part 预算。
func (b Budget) partLimit(entry string) int64 {
	if isXMLName(entry) {
		return b.MaxXMLBytes
	}
	return b.MaxMediaBytes
}
