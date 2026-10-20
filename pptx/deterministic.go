package pptx

import (
	"time"

	"github.com/F31/go-pptx/v2/internal/opc"
)

// Stable: DeterministicSpec 配置确定性保存（DETER-01a）。
//
// 只固定 ZIP 条目时间与库代管的 docProps modified；未修改的非 XML Part
// 继续走 raw 直通并保留源压缩方式。压缩规范化（Store/Deflate）属于后续
// D1b，届时以追加字段/选项的方式开放，不改变本结构既有语义。
type DeterministicSpec struct {
	// FixedTime 是所有输出条目使用的修改时间（内部按 UTC 处理）。
	// 必须位于 ZIP DOS 可表示范围 1980-01-01 至 2107-12-31。
	FixedTime time.Time
}

// WithDeterministicSave 启用确定性保存。
//
// 默认关闭；开启后同一输入文件 + 同一文档状态重复保存的输出字节一致。
// 未修改 Part 保留源压缩方式，因此不同来源打包的同一逻辑文档不在保证范围。
func WithDeterministicSave(spec DeterministicSpec) SaveOption {
	return func(o *saveOptions) {
		s := spec
		o.deterministic = &s
	}
}

func (s DeterministicSpec) validate() error {
	if s.FixedTime.IsZero() {
		return &OperationError{
			Op:      "WithDeterministicSave",
			Message: "FixedTime must not be zero",
			Err:     ErrInvalidArgument,
		}
	}
	t := s.FixedTime.UTC()
	if t.Year() < 1980 || t.Year() > 2107 {
		return &OperationError{
			Op:      "WithDeterministicSave",
			Message: "FixedTime must be within 1980-01-01..2107-12-31 (ZIP DOS time range)",
			Err:     ErrInvalidArgument,
		}
	}
	return nil
}

func (s DeterministicSpec) toOPC() *opc.Deterministic {
	return &opc.Deterministic{FixedTime: s.FixedTime.UTC()}
}

func resolveDeterministic(spec *DeterministicSpec) (*opc.Deterministic, error) {
	if spec == nil {
		return nil, nil
	}
	if err := spec.validate(); err != nil {
		return nil, err
	}
	return spec.toOPC(), nil
}

// deterministicNow 返回本次保存用于库代管 modified 的时间。
func deterministicNow(det *opc.Deterministic) time.Time {
	if det != nil {
		return det.FixedTime
	}
	return time.Now()
}
