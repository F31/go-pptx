package pptx

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"

	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// Batch 是单页批量形状构建器。所有 Add* 只校验并缓存片段；Commit 一次性
// 应用到 slide XML，避免逐对象 revision/解析开销。
//
// Stable: 句柄在 Commit 后失效；错误为 sticky——任一 Add 失败后 Commit
// 返回同一错误且文档不变。
type Batch struct {
	s     *Slide
	items []batchItem
	err   error
	done  bool
}

type batchItem struct {
	id    int64
	frag  string
	media *batchMedia
	chart *batchChart
}

type batchMedia struct {
	data   []byte
	kind   imageKind
	ox     int64
	oy     int64
	cx     int64
	cy     int64
	src    string
	alt    string
	decora bool
}

type batchChart struct {
	chartXML string
	workbook []byte
	x, y     int64
	cx, cy   int64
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
		return 0, b.fail(len(b.items), &OperationError{Op: op, Message: "width/height must be > 0", Err: ErrInvalidArgument})
	}
	frag, err := buildSpFragment(spKindTextBox, spec.X, spec.Y, spec.Width, spec.Height, "", spec.Name, spec.Text, spec.Body, spec.AltText, spec.IsDecorative)
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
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
		return 0, b.fail(len(b.items), &OperationError{Op: op, Message: "width/height must be > 0", Err: ErrInvalidArgument})
	}
	if !validPresetName(spec.Geometry) {
		return 0, b.fail(len(b.items), &OperationError{Op: op, Message: "geometry must be a non-empty preset name", Err: ErrInvalidArgument})
	}
	frag, err := buildSpFragment(spKindAutoShape, spec.X, spec.Y, spec.Width, spec.Height, spec.Geometry, spec.Name, spec.Text, BodyProps{}, spec.AltText, spec.IsDecorative)
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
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
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	layout, err := computeTableLayout(spec)
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	frag, err := buildTableFrameFragment(id, spec, layout)
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	b.add(id, frag)
	return ShapeID(id), nil
}

// AddPicture 校验媒体并缓存一个图片，返回其预分配 ShapeID。
func (b *Batch) AddPicture(ctx context.Context, src MediaSource, spec PictureSpec) (ShapeID, error) {
	const op = "Batch.AddPicture"
	id, err := b.reserve(op)
	if err != nil {
		return 0, err
	}
	data, err := readMedia(ctx, src)
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	if src == nil {
		return 0, b.fail(len(b.items), &OperationError{Op: op, Message: "media source is nil", Err: ErrInvalidArgument})
	}
	kind, err := probeImage(data, src.DeclaredType())
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	ox, oy, cx, cy, srcRect, err := pictureGeometry(kind, spec)
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	b.items = append(b.items, batchItem{id: id, media: &batchMedia{
		data: data, kind: kind, ox: ox, oy: oy, cx: cx, cy: cy, src: srcRect,
		alt: spec.AltText, decora: spec.IsDecorative,
	}})
	return ShapeID(id), nil
}

// AddChart 校验图表数据并缓存，返回其预分配 ShapeID。
func (b *Batch) AddChart(ctx context.Context, spec ChartSpec) (ShapeID, error) {
	const op = "Batch.AddChart"
	id, err := b.reserve(op)
	if err != nil {
		return 0, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	cd := ChartData{Type: spec.Type, Title: spec.Title, TitleRuns: spec.TitleRuns, Categories: spec.Categories, Series: spec.Series, DataLabel: spec.DataLabel, Axes: spec.Axes, LineSeries: spec.LineSeries, SecondaryAxis: spec.SecondaryAxis, AreaSeries: spec.AreaSeries, SecondaryLineSeries: spec.SecondaryLineSeries, SecondaryBarSeries: spec.SecondaryBarSeries, BarGrouping: spec.BarGrouping, AreaSecondaryAxis: spec.AreaSecondaryAxis, LegendPosition: spec.LegendPosition, LegendHiddenSeries: spec.LegendHiddenSeries, LegendFontSize: spec.LegendFontSize, LegendOverlay: spec.LegendOverlay, LegendFontFamily: spec.LegendFontFamily, LegendLayout: spec.LegendLayout, LegendBorder: spec.LegendBorder, LegendFill: spec.LegendFill}
	if err := validateChartData(cd, op); err != nil {
		return 0, b.fail(len(b.items), err)
	}
	if spec.Width <= 0 || spec.Height <= 0 {
		return 0, b.fail(len(b.items), &OperationError{Op: op, Message: "Width/Height must be > 0", Err: ErrInvalidArgument})
	}
	chartXML, err := buildChartSpaceXML(cd)
	if err != nil {
		return 0, b.fail(len(b.items), err)
	}
	wb, err := b.s.p.chartWorkbookBytes(ChartDataBook{SheetName: chartSheetName, Categories: spec.Categories, Series: chartWorkbookSeries(spec.Series, spec.LineSeries, spec.AreaSeries, spec.SecondaryLineSeries, spec.SecondaryBarSeries)})
	if err != nil {
		return 0, b.fail(len(b.items), Annotate(err, op))
	}
	b.items = append(b.items, batchItem{id: id, chart: &batchChart{
		chartXML: chartXML, workbook: wb, x: spec.X, y: spec.Y, cx: spec.Width, cy: spec.Height,
	}})
	return ShapeID(id), nil
}

// Len 返回当前已缓存、尚未提交的形状数量。
func (b *Batch) Len() int {
	if b == nil {
		return 0
	}
	return len(b.items)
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
	if len(b.items) == 0 {
		b.done = true
		return nil
	}
	p := b.s.p
	doc, tree, err := b.s.slideTree()
	if err != nil {
		return Annotate(err, op)
	}
	relsBase, err := relsXML(p, b.s.part)
	if err != nil {
		return Annotate(err, op)
	}
	if relsBase == nil {
		return &OperationError{Op: op, Part: string(b.s.part), Message: "slide has no rels", Err: ErrMalformedPackage}
	}
	relsOut := relsBase
	existing, ok, err := p.relsOf(b.s.part)
	if err != nil {
		return Annotate(err, op)
	}
	ridFor := func(typ string, target opc.PartName) string {
		if ok {
			for _, rel := range existing {
				if rel.Mode == opc.TargetInternal && rel.Type == typ && rel.TargetPart == target {
					return rel.ID
				}
			}
		}
		rid := nextRID(relsOut)
		prefix := "../media/"
		if typ == relChart {
			prefix = "../charts/"
		}
		relsOut = insertRel(relsOut, `<Relationship Id="`+rid+`" Type="`+typ+`" Target="`+prefix+slideName(target)+`"/>`)
		return rid
	}
	seqMedia := maxMediaSeq(p)
	mediaByName := map[string]opc.PartName{}
	chartSeq := nextPartSeq(p, "/ppt/charts/chart", ".xml")
	wbSeq := nextPartSeq(p, "/ppt/embeddings/Microsoft_Excel_Worksheet", ".xlsx")
	var ops []editplan.Operation
	var patches []xmlstore.SpanPatch
	for i, item := range b.items {
		switch {
		case item.frag != "":
		case item.media != nil:
			m := item.media
			key := fmt.Sprintf("%x/%s", sha256.Sum256(m.data), m.kind.CT)
			name, ok := mediaByName[key]
			if !ok {
				if n, exists := p.findExistingMedia(sha256.Sum256(m.data), m.kind.CT); exists {
					name = n
				} else {
					for {
						seqMedia++
						candidate := opc.PartName("/ppt/media/image" + strconv.Itoa(seqMedia) + "." + m.kind.Ext)
						if !p.hasPartCurrent(candidate) && p.addedParts[candidate].Content == nil {
							name = candidate
							break
						}
					}
					ops = append(ops, editplan.Add(name, m.data, m.kind.CT))
				}
				mediaByName[key] = name
			}
			rid := ridFor(relImage, name)
			frag, err := buildPicFragment(item.id, m.ox, m.oy, m.cx, m.cy, rid, m.src, m.alt, m.decora)
			if err != nil {
				return Annotate(&BatchItemError{Index: i, Err: err}, op)
			}
			if err := b.addFrag(&patches, tree, frag, i, op); err != nil {
				return err
			}
			continue
		case item.chart != nil:
			c := item.chart
			chartPart := opc.PartName(fmt.Sprintf("/ppt/charts/chart%d.xml", chartSeq))
			chartSeq++
			wbPart := opc.PartName(fmt.Sprintf("/ppt/embeddings/Microsoft_Excel_Worksheet%d.xlsx", wbSeq))
			wbSeq++
			chartRels := []byte(xmlDecl + `<Relationships xmlns="` + nsPkgRels + `"><Relationship Id="rId1" Type="` + relPackage + `" Target="../embeddings/` + slideName(wbPart) + `"/></Relationships>`)
			ops = append(ops, editplan.Add(chartPart, []byte(xmlDecl+string(c.chartXML)), ctChartPart))
			ops = append(ops, editplan.Add(wbPart, c.workbook, ctWorkbook))
			ops = append(ops, relsPlanOp(p, chartPart, chartRels))
			rid := ridFor(relChart, chartPart)
			frag := buildChartFrameFragment(item.id, c.x, c.y, c.cx, c.cy, rid)
			if err := b.addFrag(&patches, tree, frag, i, op); err != nil {
				return err
			}
			continue
		}
		if err := b.addFrag(&patches, tree, item.frag, i, op); err != nil {
			return err
		}
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), patches)
	if err != nil {
		return Annotate(mapXMLError(err), op)
	}
	ops = append(ops, editplan.Patch(b.s.part, out))
	if string(relsOut) != string(relsBase) {
		ops = append(ops, relsPlanOp(p, b.s.part, relsOut))
	}
	if err := applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return Annotate(err, op)
	}
	b.done = true
	b.items = nil
	return nil
}

func (b *Batch) addFrag(patches *[]xmlstore.SpanPatch, tree *xmlstore.NodeRecord, frag string, index int, op string) error {
	ap, err := xmlstore.AppendChild(tree, []byte(frag))
	if err != nil {
		return Annotate(&BatchItemError{Index: index, Err: mapXMLError(err)}, op)
	}
	*patches = append(*patches, ap)
	return nil
}

func (b *Batch) add(id int64, frag string) {
	frag = strings.ReplaceAll(frag, `__SHAPE_ID__`, intString64(id))
	b.items = append(b.items, batchItem{id: id, frag: frag})
}

func (b *Batch) fail(index int, err error) error {
	if b.err == nil {
		b.err = &BatchItemError{Index: index, Err: err}
	}
	return b.err
}

func maxMediaSeq(p *Presentation) int {
	max := 0
	consider := func(name opc.PartName) {
		s := string(name)
		const prefix = "/ppt/media/image"
		if !strings.HasPrefix(s, prefix) {
			return
		}
		rest := s[len(prefix):]
		d := 0
		for d < len(rest) && rest[d] >= '0' && rest[d] <= '9' {
			d++
		}
		if d == 0 {
			return
		}
		if n, err := strconv.Atoi(rest[:d]); err == nil && n > max {
			max = n
		}
	}
	for _, n := range p.pk.PartNames() {
		consider(n)
	}
	for n := range p.addedParts {
		consider(n)
	}
	return max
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
	return b.s.p.allocShapeID()
}
