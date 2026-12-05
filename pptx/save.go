// 本文件汇集"保存链路"的公共入口——SaveReport 类型 + Presentation 的
// Close / Save / Write 方法——对齐设计文档 §3"save.go"清单。
//
// Save 是原子保存的对外门面：默认拒绝覆盖与原位保存（同 §5 源文件仍
// 惰性读取），底层走 opc.SavePlan 的同目录临时文件 + 原子替换语义
//（SAVE-02）。Write 把同一份 SavePlan 落到 io.Writer，I/O 失败时
// 错误明确表明输出可能不完整。
//
// Close 负责释放 Open 持有的文件资源；重复 Close 返回 ErrClosed（与
// 其它公共方法一致的 closed-guard 语义）。

package pptx

import (
	"context"
	"io"

	"github.com/F31/go-pptx/v2/internal/opc"
)

// SaveReport 是一次保存的结果。
type SaveReport struct {
	// Revision 是保存所基于的文档 revision。
	Revision uint64
	// Deterministic 表示本次保存启用了确定性模式。
	Deterministic bool
	// ChangedParts 是输出中发生变化的 Part 名（排序）。
	ChangedParts []string
	// Diagnostics 是保存计划的非阻断诊断（按稳定顺序排列）。
	Diagnostics []Diagnostic
	// RawParts 是未变 Part 走 raw 直通的数量。
	RawParts int
	// StreamedParts 是未变 Part 退回流式复制的数量。
	StreamedParts int
	// PatchedParts 是写出补丁 Part 的数量。
	PatchedParts int
	// NewParts 是写出新增 Part 的数量。
	NewParts int
}

// SavePartAction 是保存预览中单个 Part 的计划动作。
type SavePartAction string

const (
	// SavePartCopy 表示未修改，按原字节复制。
	SavePartCopy SavePartAction = "copy"
	// SavePartPatch 表示写入新字节。
	SavePartPatch SavePartAction = "patch"
	// SavePartAdd 表示新增 Part。
	SavePartAdd SavePartAction = "add"
	// SavePartDelete 表示从输出中删除。
	SavePartDelete SavePartAction = "delete"
)

// SavePartPreview 是保存预览中的单个 Part。
type SavePartPreview struct {
	// Name 是 Part 名（以 / 开头）。
	Name string
	// Action 是计划动作。
	Action SavePartAction
	// NewBytes 是 patch/add 动作的新内容字节数；copy/delete 为 0。
	NewBytes int
}

// SavePreview 是保存前的只读计划快照。
type SavePreview struct {
	// Revision 是预览所基于的文档 revision。
	Revision uint64
	// AutoModifiedPending 表示 Save/Write 会先刷新由库代管的
	// dcterms:modified；该刷新不在本次只读预览中体现。
	AutoModifiedPending bool
	// Parts 是输出条目计划（按 Part 名排序）。
	Parts []SavePartPreview
	// ChangedParts 是 patch/add/delete 的 Part 名（排序）。
	ChangedParts []string
	// Diagnostics 是计划期非阻断诊断（按稳定顺序排列）。
	Diagnostics []Diagnostic
}

// PreviewSave 返回当前 revision 的保存计划摘要，不写文件、不递增 revision。
//
// 与 Save/Write 的差异：库代管的 core.xml 修改时间只在真正保存前刷新，
// 若 AutoModifiedPending=true，实际保存会在预览结果之外再补丁 core.xml。
func (p *Presentation) PreviewSave() (SavePreview, error) {
	const op = "Presentation.PreviewSave"
	if p.closed {
		return SavePreview{}, Annotate(ErrClosed, op)
	}
	rev, plan, err := p.buildPlan()
	if err != nil {
		return SavePreview{}, Annotate(err, op)
	}
	out := SavePreview{
		Revision:            rev,
		AutoModifiedPending: p.coreAutoModified,
		Parts:               make([]SavePartPreview, 0, len(plan.Entries)),
		ChangedParts:        make([]string, 0, len(plan.ChangedParts)),
		Diagnostics:         planDiagnostics(plan),
	}
	for _, e := range plan.Entries {
		out.Parts = append(out.Parts, SavePartPreview{
			Name:     string(e.Name),
			Action:   savePartAction(e.Action),
			NewBytes: len(e.Content),
		})
	}
	for _, name := range plan.ChangedParts {
		out.ChangedParts = append(out.ChangedParts, string(name))
	}
	return out, nil
}

func savePartAction(a opc.EntryAction) SavePartAction {
	switch a {
	case opc.EmitPatched:
		return SavePartPatch
	case opc.EmitNew:
		return SavePartAdd
	case opc.Omit:
		return SavePartDelete
	default:
		return SavePartCopy
	}
}

func planDiagnostics(plan *opc.SavePlan) []Diagnostic {
	out := make([]Diagnostic, 0, len(plan.Diagnostics))
	for _, d := range plan.Diagnostics {
		out = append(out, Diagnostic{
			Code: d.Code, Severity: SeverityInfo, Part: string(d.Part), Message: d.Message,
		})
	}
	return out
}

// Close 释放资源。Open 打开的文件在此关闭；此后任何方法返回 ErrClosed。
//
// Close 本身**幂等**：重复调用一律返回 nil。理由 —— `defer p.Close()` 是标准
// 惯用法，调用方常在显式 Close 之外再挂一个 defer（或把 Close 放进公共清理
// 函数）；旧实现第二次调用返回 ErrClosed，会让"清理"路径产生伪错误，既误导
// 也无法与真正的关闭失败区分。真正的关闭失败（srcFile.Close 出错）仍在首次
// 调用时返回。
func (p *Presentation) Close() error {
	if p.closed {
		return nil
	}
	p.closed = true
	if p.srcFile != nil {
		err := p.srcFile.Close()
		p.srcFile = nil
		if err != nil {
			return Annotate(err, "Presentation.Close")
		}
	}
	return nil
}

// Save 将当前文档原子保存到 path（同目录临时文件 → 校验 → 原子替换）。
//
// 默认拒绝覆盖已存在目标（WithSaveOverwrite 启用）；且拒绝与源文件
// 同一文件实体的原位保存——源文件仍被惰性读取，安全原位替换待后续
// 版本（方案 §5）。返回的 SaveReport 基于保存时的 revision 快照。
//
// ctx 允许为 nil（等价于 context.Background），与 Write/Validate 一致：
// 三者此前口径不一（Write 做 nil 归一化、Save 直接 ctx.Err() → nil 解引用
// panic），现统一按"调用方未关心取消"处理。
func (p *Presentation) Save(ctx context.Context, path string, opts ...SaveOption) (SaveReport, error) {
	o := saveOptions{}
	for _, fn := range opts {
		fn(&o)
	}
	det, err := resolveDeterministic(o.deterministic)
	if err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Save")
	}
	if p.closed {
		return SaveReport{}, Annotate(ErrClosed, "Presentation.Save")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Save")
	}
	if path == "" {
		return SaveReport{}, Annotate(ErrInvalidArgument, "Presentation.Save")
	}
	if p.sameSourceEntity(path) {
		return SaveReport{}, &OperationError{
			Op:      "Presentation.Save",
			Message: "saving to the source file is not supported; choose a new output path (in-place replace arrives in a later version)",
			Err:     ErrInvalidArgument,
		}
	}

	// Modified 未显式指定时由库代管：普通保存刷新为当前时间，
	// 确定性保存使用 FixedTime。
	if err := p.flushAutoModifiedAt(deterministicNow(det)); err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Save")
	}
	rev, plan, err := p.buildPlan()
	if err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Save")
	}
	if p.rev != rev { // 计划期间的变更检测（§18）
		return SaveReport{}, Annotate(ErrConcurrentModification, "Presentation.Save")
	}
	stats, err := plan.SaveToFileWithStats(p.pk, path,
		opc.WithOverwrite(o.overwrite), opc.WithDurability(o.durability),
		opc.WithDeterministic(det))
	if err != nil {
		return SaveReport{}, Annotate(mapOCError(err), "Presentation.Save")
	}
	return planReport(rev, plan, det != nil, stats), nil
}

// Write 将当前文档写入 w。已写入的字节无法回滚；I/O 失败时错误明确
// 表明输出可能不完整（方案 §5）。
func (p *Presentation) Write(ctx context.Context, w io.Writer, opts ...SaveOption) (SaveReport, error) {
	o := saveOptions{}
	for _, fn := range opts {
		fn(&o)
	}
	det, err := resolveDeterministic(o.deterministic)
	if err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Write")
	}
	if p.closed {
		return SaveReport{}, Annotate(ErrClosed, "Presentation.Write")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Write")
	}
	if w == nil {
		return SaveReport{}, Annotate(ErrInvalidArgument, "Presentation.Write")
	}
	// Modified 未显式指定时由库代管：普通保存刷新为当前时间，
	// 确定性保存使用 FixedTime。
	if err := p.flushAutoModifiedAt(deterministicNow(det)); err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Write")
	}
	rev, plan, err := p.buildPlan()
	if err != nil {
		return SaveReport{}, Annotate(err, "Presentation.Write")
	}
	if p.rev != rev {
		return SaveReport{}, Annotate(ErrConcurrentModification, "Presentation.Write")
	}
	stats, err := plan.WriteWithStats(p.pk, w, opc.WithWriteDeterministic(det))
	if err != nil {
		return SaveReport{}, &OperationError{
			Op:      "Presentation.Write",
			Message: "write failed; output may be incomplete and cannot be rolled back",
			Err:     mapOCError(err),
		}
	}
	return planReport(rev, plan, det != nil, stats), nil
}
