package pptx

import (
	"context"
	"fmt"
	"strings"

	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// Batch 是单页批量形状构建器。所有 Add* 只校验并缓存片段；Commit 一次性
// 应用到 slide XML，避免逐对象 revision/解析开销。
//
// Stable: 句柄在 Commit 后失效；错误为 sticky——任一 Add 失败后 Commit
// 返回同一错误且文档不变。
type Batch struct {
	s         *Slide
	fragments []string
	err       error
	done      bool
}

// BatchItemError 描述批次内某项校验失败的位置。
type BatchItemError struct {
	Index int
	Err   error
}

func (e *BatchItemError) Error() string { return fmt.Sprintf("batch item %d: %v", e.Index, e.Err) }
func (e *BatchItemError) Unwrap() error { return e.Err }

// NewBatch 创建当前页的批量构建器。幻灯片已关闭时返回 ErrClosed。
func (s *Slide) NewBatch() (*Batch, error) {
	if err := s.alive(); err != nil {
		return nil, Annotate(err, "Slide.NewBatch")
	}
	return &Batch{s: s}, nil
}

// AddTextBox 校验并缓存一个文本框，返回其预分配 ShapeID。
func (b *Batch) AddTextBox(spec TextBoxSpec) (ShapeID, error) {
	const op = "Batch.AddTextBox"
	id, err := b.reserve(op)
	if err != nil {
		return 0, err
	}
	if spec.Width <= 0 || spec.Height <= 0 {
		return 0, b.fail(len(b.fragments), &OperationError{Op: op, Message: "width/height must be > 0", Err: ErrInvalidArgument})
	}
	frag, err := buildSpFragment(spKindTextBox, spec.X, spec.Y, spec.Width, spec.Height, "", spec.Name, spec.Text, spec.Body, spec.AltText, spec.IsDecorative)
	if err != nil {
		return 0, b.fail(len(b.fragments), Annotate(err, op))
	}
	b.add(id, frag)
	return ShapeID(id), nil
}

// AddAutoShape 校验并缓存一个自选图形，返回其预分配 ShapeID。
func (b *Batch) AddAutoShape(spec AutoShapeSpec) (ShapeID, error) {
	const op = "Batch.AddAutoShape"
	id, err := b.reserve(op)
	if err != nil {
		return 0, err
	}
	if spec.Width <= 0 || spec.Height <= 0 {
		return 0, b.fail(len(b.fragments), &OperationError{Op: op, Message: "width/height must be > 0", Err: ErrInvalidArgument})
	}
	if !validPresetName(spec.Geometry) {
		return 0, b.fail(len(b.fragments), &OperationError{Op: op, Message: "geometry must be a non-empty preset name", Err: ErrInvalidArgument})
	}
	frag, err := buildSpFragment(spKindAutoShape, spec.X, spec.Y, spec.Width, spec.Height, spec.Geometry, spec.Name, spec.Text, BodyProps{}, spec.AltText, spec.IsDecorative)
	if err != nil {
		return 0, b.fail(len(b.fragments), Annotate(err, op))
	}
	b.add(id, frag)
	return ShapeID(id), nil
}

// AddTable 校验并缓存一张表格，返回其预分配 ShapeID。
func (b *Batch) AddTable(ctx context.Context, spec TableSpec) (ShapeID, error) {
	const op = "Batch.AddTable"
	id, err := b.reserve(op)
	if err != nil {
		return 0, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return 0, b.fail(len(b.fragments), Annotate(err, op))
	}
	layout, err := computeTableLayout(spec)
	if err != nil {
		return 0, b.fail(len(b.fragments), Annotate(err, op))
	}
	frag, err := buildTableFrameFragment(id, spec, layout)
	if err != nil {
		return 0, b.fail(len(b.fragments), Annotate(err, op))
	}
	b.add(id, frag)
	return ShapeID(id), nil
}

// Len 返回当前已缓存、尚未提交的形状数量。
func (b *Batch) Len() int {
	if b == nil {
		return 0
	}
	return len(b.fragments)
}

// Commit 把批次内全部形状追加到页面末尾，并只提交一次事务。
// 已有 Add 错误、已提交或页面失效时返回错误且不修改文档。
func (b *Batch) Commit() error {
	const op = "Batch.Commit"
	if b == nil || b.s == nil {
		return &OperationError{Op: op, Message: "nil batch", Err: ErrInvalidArgument}
	}
	if b.err != nil {
		return Annotate(b.err, op)
	}
	if b.done {
		return &OperationError{Op: op, Message: "batch already committed", Err: ErrInvalidArgument}
	}
	if err := b.s.alive(); err != nil {
		return Annotate(err, op)
	}
	if len(b.fragments) == 0 {
		b.done = true
		return nil
	}
	doc, tree, err := b.s.slideTree()
	if err != nil {
		return Annotate(err, op)
	}
	var patches []xmlstore.SpanPatch
	for i, frag := range b.fragments {
		ap, err := xmlstore.AppendChild(tree, []byte(frag))
		if err != nil {
			return Annotate(&BatchItemError{Index: i, Err: mapXMLError(err)}, op)
		}
		patches = append(patches, ap)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(b.s.p, b.s.part, out); err != nil {
		return Annotate(err, op)
	}
	b.done = true
	b.fragments = nil
	return nil
}

func (b *Batch) reserve(op string) (int64, error) {
	if b == nil || b.s == nil {
		return 0, &OperationError{Op: op, Message: "nil batch", Err: ErrInvalidArgument}
	}
	if b.err != nil {
		return 0, b.err
	}
	if b.done {
		return 0, &OperationError{Op: op, Message: "batch already committed", Err: ErrInvalidArgument}
	}
	if err := b.s.alive(); err != nil {
		return 0, Annotate(err, op)
	}
	id, err := b.s.p.allocShapeID()
	if err != nil {
		return 0, Annotate(err, op)
	}
	return id, nil
}

func (b *Batch) add(id int64, frag string) {
	frag = strings.ReplaceAll(frag, `__SHAPE_ID__`, intString64(id))
	b.fragments = append(b.fragments, frag)
}

func (b *Batch) fail(index int, err error) error {
	if b.err == nil {
		b.err = &BatchItemError{Index: index, Err: err}
	}
	return b.err
}
