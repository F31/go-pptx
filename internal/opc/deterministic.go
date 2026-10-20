package opc

import (
	"encoding/binary"
	"fmt"
	"time"
)

// Deterministic 是保存层的确定性元数据配置（DETER-01a）。
//
// 仅固定 ZIP 条目的修改时间；未修改的非 XML Part 继续走 raw 直通，保留源
// 压缩方法与压缩帧。压缩规范化（Store/Deflate）属 D1b，未在此处开放。
type Deterministic struct {
	// FixedTime 是所有输出条目使用的修改时间（UTC）。
	FixedTime time.Time
}

var (
	deterministicMinTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	deterministicMaxTime = time.Date(2107, 12, 31, 23, 59, 59, 0, time.UTC)
)

// validate 校验 FixedTime 是否落在 ZIP DOS 时间可表示的范围内。
func (d *Deterministic) validate() error {
	if d == nil {
		return nil
	}
	t := d.FixedTime.UTC()
	if t.IsZero() {
		return fmt.Errorf("opc: deterministic fixed time must not be zero")
	}
	if t.Before(deterministicMinTime) || t.After(deterministicMaxTime) {
		return fmt.Errorf("opc: deterministic fixed time %s outside 1980-01-01..2107-12-31", t.Format(time.RFC3339))
	}
	return nil
}

// normalizedFixedTime 返回 UTC 后的固定时间；调用方需先 validate。
func (d *Deterministic) normalizedFixedTime() time.Time {
	return d.FixedTime.UTC()
}

// stripTimestampExtra 移除 ZIP Extra 中的时间类字段，保留 zip64 等必要字段。
//
// raw 直通复制源 FileHeader 时，CreateRaw 不会像 CreateHeader 那样处理
// Modified 与 Extra；若不剔除 extended timestamp/NTFS 等字段，reader
// 仍可能从 Extra 读到源时间，违背“所有条目 Modified 固定”的契约。
func stripTimestampExtra(extra []byte) []byte {
	if len(extra) == 0 {
		return nil
	}
	out := make([]byte, 0, len(extra))
	for len(extra) >= 4 {
		id := binary.LittleEndian.Uint16(extra[0:2])
		n := int(binary.LittleEndian.Uint16(extra[2:4]))
		if n > len(extra)-4 {
			// 尾部畸形：原样保留，避免把损坏数据截断成另一种损坏。
			out = append(out, extra...)
			return out
		}
		if !isTimestampExtraID(id) {
			out = append(out, extra[:4+n]...)
		}
		extra = extra[4+n:]
	}
	if len(extra) > 0 {
		out = append(out, extra...)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func isTimestampExtraID(id uint16) bool {
	switch id {
	case 0x5455, // extended timestamp
		0x000a, // NTFS
		0x5855, // Info-ZIP Unix
		0x7855: // Info-ZIP Unix2
		return true
	}
	return false
}
