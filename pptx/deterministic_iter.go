package pptx

import (
	"sort"

	"github.com/F31/go-pptx/v2/internal/opc"
)

// sortedAddedPartNames 返回会话新增 Part 的确定性顺序。
//
// DETER-01c：媒体去重、版式来源等“返回第一个匹配”的路径不能直接遍历
// map，否则同一操作序列可能因 Go map 迭代顺序得到不同结果。所有早退
// 选择必须走本 helper（或等价的显式排序）。
func (p *Presentation) sortedAddedPartNames() []opc.PartName {
	names := make([]opc.PartName, 0, len(p.addedParts))
	for name := range p.addedParts {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	return names
}
