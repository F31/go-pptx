package pptx

import (
	"context"
	"fmt"
	"strings"

	tablepkg "github.com/F31/go-pptx/v2/internal/document/table"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// 本文件实现表格的**创建侧**（TABLE-03，方案 §9.3）：
//
//   - Slide.AddTable 在页面追加一张新表格（p:graphicFrame 内嵌 a:tbl，无
//     独立 Part，与图表/图片的"外部 Part + 关系"路径不同）。表格图形数据
//     直接写在 slide XML 里，因此只走单 Part 补丁（ApplyPatches），不需要
//     编辑关系流。
//   - 返回的 *TableShape 与读侧共用同一套句柄（locateTbl/RowCount/Cell），
//     创建后即可继续编辑单元格与样式。
//
// 稳定性承诺：只新增公开 API + 常量，不修改既有方法签名。

// TableSpec 描述新建表格。坐标与尺寸为 EMU（914400/inch）。
//
// Rows 是行主序的单元格文本（行数 >= 1、每行列数一致且 >= 1）。单元格
// 文本中的 '\n' 会按段落拆分（与 TextBoxSpec 的换行语义一致）。
// ColWidths 是每列宽度（总和 = Width，可选；缺省按列数均分 Width）。
type TableSpec struct {
	// X, Y 是左上角偏移（可为负）。
	X, Y int64
	// Width, Height 是表格区域尺寸；必须 > 0（ErrInvalidArgument）。
	Width, Height int64
	// Name 是形状名；空时默认 "Table <id>"。
	Name string
	// Rows 是单元格文本矩阵（行主序）。
	Rows [][]string
	// ColWidths 是每列宽度（EMU）。长度必须等于列数；为空时均分 Width。
	ColWidths []int64
	// RowHeights 是每行高度（EMU）。长度必须等于行数；为空时均分 Height。
	RowHeights []int64
	// FirstRow / BandRow 开关写进 a:tblPr（不带样式 ID，PowerPoint 使用
	// 默认表格样式；对应读侧 TableShape.StyleFlags）。
	FirstRow bool
	BandRow  bool
}

// AddTable 在页面追加一张表格（z-order 最上层），返回其句柄。
//
// 表格图形数据内嵌在 slide XML（a:graphicData uri=".../table" + a:tbl），
// 不创建额外 Part / 关系。返回句柄可直接用于 cells 读写与样式访问。
func (s *Slide) AddTable(ctx context.Context, spec TableSpec) (*TableShape, error) {
	const op = "Slide.AddTable"
	if err := s.alive(); err != nil {
		return nil, Annotate(err, op)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, Annotate(err, op)
	}
	if err := validateTableSpec(spec); err != nil {
		return nil, err
	}
	doc, tree, err := s.slideTree()
	if err != nil {
		return nil, Annotate(err, op)
	}
	id, err := s.p.allocShapeID()
	if err != nil {
		return nil, Annotate(err, op)
	}
	frag, err := buildTableFrameFragment(id, spec)
	if err != nil {
		return nil, Annotate(err, op)
	}
	ap, err := xmlstore.AppendChild(tree, []byte(frag))
	if err != nil {
		return nil, Annotate(mapXMLError(err), op)
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{ap})
	if err != nil {
		return nil, Annotate(mapXMLError(err), op)
	}
	if err := applySinglePartPatch(s.p, s.part, out); err != nil {
		return nil, Annotate(err, op)
	}
	return s.tableHandleByID(id), nil
}

// validateTableSpec 校验表格规格：尺寸/行列必须是一个合法矩形。
func validateTableSpec(spec TableSpec) error {
	if spec.Width <= 0 || spec.Height <= 0 {
		return &OperationError{Op: "Slide.AddTable", Message: "width/height must be > 0", Err: ErrInvalidArgument}
	}
	rows := len(spec.Rows)
	if rows == 0 {
		return &OperationError{Op: "Slide.AddTable", Message: "at least one row is required", Err: ErrInvalidArgument}
	}
	cols := len(spec.Rows[0])
	if cols == 0 {
		return &OperationError{Op: "Slide.AddTable", Message: "at least one column is required", Err: ErrInvalidArgument}
	}
	for i, row := range spec.Rows {
		if len(row) != cols {
			return &OperationError{
				Op: "Slide.AddTable",
				Message: fmt.Sprintf("ragged rows: row 0 has %d cells but row %d has %d",
					cols, i, len(row)),
				Err: ErrInvalidArgument,
			}
		}
	}
	if len(spec.ColWidths) > 0 && len(spec.ColWidths) != cols {
		return &OperationError{
			Op:      "Slide.AddTable",
			Message: fmt.Sprintf("ColWidths length %d does not match column count %d", len(spec.ColWidths), cols),
			Err:     ErrInvalidArgument,
		}
	}
	if len(spec.RowHeights) > 0 && len(spec.RowHeights) != rows {
		return &OperationError{
			Op:      "Slide.AddTable",
			Message: fmt.Sprintf("RowHeights length %d does not match row count %d", len(spec.RowHeights), rows),
			Err:     ErrInvalidArgument,
		}
	}
	return nil
}

// buildTableFrameFragment 构造 p:graphicFrame 片段（内嵌 a:tbl）。
//
// 表格图形框与图表一样是 spTree 的直接子元素；a:/r: 前缀由页面根元素
// 作用域解析（与 buildChartFrameFragment 一致）。
func buildTableFrameFragment(id int64, spec TableSpec) (string, error) {
	rows := len(spec.Rows)
	cols := len(spec.Rows[0])

	flags := ""
	if spec.FirstRow {
		flags += ` firstRow="1"`
	} else {
		flags += ` firstRow="0"`
	}
	if spec.BandRow {
		flags += ` bandRow="1"`
	} else {
		flags += ` bandRow="0"`
	}

	name := spec.Name
	if name == "" {
		name = fmt.Sprintf("Table %d", id)
	}
	escName, err := xmlstore.EscapeAttrValue(name, '"')
	if err != nil {
		return "", &OperationError{Op: "Slide.AddTable", Message: "invalid name", Err: mapXMLError(err)}
	}

	// 列宽：显式 ColWidths 或均分 Width。
	widths := make([]int64, cols)
	if len(spec.ColWidths) == cols {
		copy(widths, spec.ColWidths)
	} else {
		base := spec.Width / int64(cols)
		rem := spec.Width % int64(cols)
		for c := range widths {
			widths[c] = base
			if int64(c) < rem {
				widths[c]++
			}
		}
	}
	heights := make([]int64, rows)
	if len(spec.RowHeights) == rows {
		copy(heights, spec.RowHeights)
	} else {
		base := spec.Height / int64(rows)
		rem := spec.Height % int64(rows)
		for r := range heights {
			heights[r] = base
			if int64(r) < rem {
				heights[r]++
			}
		}
	}

	var b strings.Builder
	b.WriteString(`<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="`)
	b.WriteString(intString64(id))
	b.WriteString(`" name="`)
	b.WriteString(escName)
	b.WriteString(`"/><p:cNvGraphicFramePr><a:graphicFrameLocks noGrp="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr>`)
	b.WriteString(`<p:xfrm><a:off x="`)
	b.WriteString(intString64(spec.X))
	b.WriteString(`" y="`)
	b.WriteString(intString64(spec.Y))
	b.WriteString(`"/><a:ext cx="`)
	b.WriteString(intString64(spec.Width))
	b.WriteString(`" cy="`)
	b.WriteString(intString64(spec.Height))
	b.WriteString(`"/></p:xfrm>`)
	b.WriteString(`<a:graphic><a:graphicData uri="` + tablepkg.GraphicURI + `"><a:tbl>`)
	b.WriteString(`<a:tblPr` + flags + `/>`)
	b.WriteString(`<a:tblGrid>`)
	for _, w := range widths {
		b.WriteString(`<a:gridCol w="`)
		b.WriteString(intString64(w))
		b.WriteString(`"/>`)
	}
	b.WriteString(`</a:tblGrid>`)
	for r := 0; r < rows; r++ {
		b.WriteString(`<a:tr h="`)
		b.WriteString(intString64(heights[r]))
		b.WriteString(`">`)
		for c := 0; c < cols; c++ {
			if err := writeTableCell(&b, spec.Rows[r][c]); err != nil {
				return "", err
			}
		}
		b.WriteString(`</a:tr>`)
	}
	b.WriteString(`</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`)
	return b.String(), nil
}

// writeTableCell 写一个 a:tc：txBody(bodyPr + 按 '\n' 分段的 a:p/a:r/a:t) + tcPr。
func writeTableCell(b *strings.Builder, text string) error {
	b.WriteString(`<a:tc><a:txBody><a:bodyPr/>`)
	lines := strings.Split(text, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}
	for _, line := range lines {
		b.WriteString(`<a:p>`)
		if line != "" {
			esc, err := xmlstore.EscapeText(line)
			if err != nil {
				return &OperationError{Op: "Slide.AddTable", Message: "invalid cell text", Err: mapXMLError(err)}
			}
			b.WriteString(`<a:r><a:t>` + esc + `</a:t></a:r>`)
		}
		b.WriteString(`</a:p>`)
	}
	b.WriteString(`</a:txBody><a:tcPr/></a:tc>`)
	return nil
}

// tableHandleByID 在提交后定位 spTree 内 cNvPr@id 匹配的表格 graphicFrame。
// 定位失败返回零值句柄（后续操作将得到 ErrStaleHandle，不 panic）。
func (s *Slide) tableHandleByID(id int64) *TableShape {
	doc, err := s.p.docOf(s.part)
	if err != nil {
		return &TableShape{shapeNode: shapeNode{p: s.p, part: s.part}}
	}
	tree := firstSpTree(doc)
	if tree == nil {
		return &TableShape{shapeNode: shapeNode{p: s.p, part: s.part}}
	}
	for _, cid := range tree.Children {
		c := doc.Node(cid)
		if c == nil || c.Namespace != nsPresentationML || c.Local() != "graphicFrame" {
			continue
		}
		if nid, ok := shapeCNvPrID(doc, c); ok && nid == id {
			return &TableShape{shapeNode: shapeNode{
				p: s.p, part: s.part, path: recordPath(doc, c.ID), idHint: shapeNodeIDFromRecord(doc, c.ID),
			}}
		}
	}
	return &TableShape{shapeNode: shapeNode{p: s.p, part: s.part}}
}
