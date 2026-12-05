package pptx

import (
	"context"

	"github.com/F31/go-pptx/v2/internal/opc"
)

// MasterRef 是 slideMaster 的受控引用，绑定所属 Presentation。
// v2.3 首批提供背景读写；版式创建在 layout_write.go 追加。
//
// Stable: 字段集与现有方法在 v2.3 后保持稳定；仅允许追加。
type MasterRef struct {
	p    *Presentation
	part opc.PartName
}

// Master 返回零基下标对应的 slideMaster 句柄；越界 ErrOutOfRange。
func (p *Presentation) Master(index int) (*MasterRef, error) {
	if p.closed {
		return nil, Annotate(ErrClosed, "Presentation.Master")
	}
	masters, err := p.listMasterParts()
	if err != nil {
		return nil, Annotate(err, "Presentation.Master")
	}
	if index < 0 || index >= len(masters) {
		return nil, &OperationError{Op: "Presentation.Master", Message: "master index out of range", Err: ErrOutOfRange}
	}
	return &MasterRef{p: p, part: masters[index]}, nil
}

// Masters 返回全部 slideMaster 句柄（文档序）。
func (p *Presentation) Masters() ([]*MasterRef, error) {
	if p.closed {
		return nil, Annotate(ErrClosed, "Presentation.Masters")
	}
	parts, err := p.listMasterParts()
	if err != nil {
		return nil, Annotate(err, "Presentation.Masters")
	}
	out := make([]*MasterRef, 0, len(parts))
	for _, part := range parts {
		out = append(out, &MasterRef{p: p, part: part})
	}
	return out, nil
}

// PartName 返回母版 Part 名。
func (m *MasterRef) PartName() opc.PartName {
	if m == nil {
		return ""
	}
	return m.part
}

// Name 返回母版名称（p:cSld@name）；失败返回空串。
func (m *MasterRef) Name() string {
	if m == nil || m.p == nil || m.p.closed {
		return ""
	}
	doc, err := m.p.docOf(m.part)
	if err != nil {
		return ""
	}
	cSld := childOfKind(doc, doc.Root(), nsPresentationML, "cSld", 0)
	if cSld == nil {
		return ""
	}
	v, _ := cSld.Attr("", "name")
	return v
}

// SetBackground 设置母版背景。
func (m *MasterRef) SetBackground(ctx context.Context, spec BackgroundSpec) error {
	if m == nil || m.p == nil || m.p.closed {
		return Annotate(ErrClosed, "MasterRef.SetBackground")
	}
	return m.p.setBackgroundForPart(ctx, m.part, spec, "MasterRef.SetBackground")
}

// Background 返回母版本地背景状态。
func (m *MasterRef) Background() (BackgroundInfo, error) {
	if m == nil || m.p == nil || m.p.closed {
		return BackgroundInfo{}, Annotate(ErrClosed, "MasterRef.Background")
	}
	return m.p.backgroundOf(m.part, "MasterRef.Background")
}
