package pptx

import (
	"fmt"
	"strconv"
	"strings"
)

// tableBuildLayout 是表格创建期的已校验布局。
//
// anchors/owner 为 nil 表示 Rows 简写路径；结构化路径下 owner 指向覆盖该
// 格位的锚点 CellSpec，anchors 仅在锚点位置非 nil。
type tableBuildLayout struct {
	rows, cols      int
	widths, heights []int64
	anchors         [][]*CellSpec
	owner           [][]*CellSpec
}

func computeTableLayout(spec TableSpec) (tableBuildLayout, error) {
	if spec.Width <= 0 || spec.Height <= 0 {
		return tableBuildLayout{}, &OperationError{
			Op: "Slide.AddTable", Message: "width/height must be > 0", Err: ErrInvalidArgument,
		}
	}

	var layout tableBuildLayout
	if len(spec.Cells) == 0 {
		rows := len(spec.Rows)
		if rows == 0 {
			return tableBuildLayout{}, &OperationError{
				Op: "Slide.AddTable", Message: "at least one row is required", Err: ErrInvalidArgument,
			}
		}
		cols := len(spec.Rows[0])
		if cols == 0 {
			return tableBuildLayout{}, &OperationError{
				Op: "Slide.AddTable", Message: "at least one column is required", Err: ErrInvalidArgument,
			}
		}
		for i, row := range spec.Rows {
			if len(row) != cols {
				return tableBuildLayout{}, &OperationError{
					Op: "Slide.AddTable",
					Message: fmt.Sprintf("ragged rows: row 0 has %d cells but row %d has %d",
						cols, i, len(row)),
					Err: ErrInvalidArgument,
				}
			}
		}
		layout.rows, layout.cols = rows, cols
	} else {
		if len(spec.Rows) > 0 {
			return tableBuildLayout{}, &OperationError{
				Op: "Slide.AddTable", Message: "Rows and Cells are mutually exclusive", Err: ErrInvalidArgument,
			}
		}
		rows, cols, err := structuredTableDims(spec.Cells)
		if err != nil {
			return tableBuildLayout{}, err
		}
		layout.rows, layout.cols = rows, cols
		layout.anchors = make([][]*CellSpec, rows)
		layout.owner = make([][]*CellSpec, rows)
		for r := range layout.anchors {
			layout.anchors[r] = make([]*CellSpec, cols)
			layout.owner[r] = make([]*CellSpec, cols)
		}
		for i := range spec.Cells {
			cell := &spec.Cells[i]
			rs, cs, err := cellSpans(cell)
			if err != nil {
				return tableBuildLayout{}, err
			}
			for r := cell.Row; r < cell.Row+rs; r++ {
				for c := cell.Col; c < cell.Col+cs; c++ {
					if layout.owner[r][c] != nil {
						return tableBuildLayout{}, &OperationError{
							Op: "Slide.AddTable",
							Message: fmt.Sprintf("cell (%d,%d) overlaps cell anchored at (%d,%d)",
								r, c, layout.owner[r][c].Row, layout.owner[r][c].Col),
							Err: ErrInvalidArgument,
						}
					}
					layout.owner[r][c] = cell
				}
			}
			layout.anchors[cell.Row][cell.Col] = cell
		}
	}

	widths, err := tableAxisSizes(spec.Width, layout.cols, spec.ColWidths, "ColWidths")
	if err != nil {
		return tableBuildLayout{}, err
	}
	heights, err := tableAxisSizes(spec.Height, layout.rows, spec.RowHeights, "RowHeights")
	if err != nil {
		return tableBuildLayout{}, err
	}
	layout.widths, layout.heights = widths, heights
	return layout, nil
}

func structuredTableDims(cells []CellSpec) (rows, cols int, err error) {
	for i := range cells {
		c := &cells[i]
		if c.Row < 0 || c.Col < 0 {
			return 0, 0, &OperationError{
				Op:      "Slide.AddTable",
				Message: fmt.Sprintf("cell %d has negative row/col (%d,%d)", i, c.Row, c.Col),
				Err:     ErrInvalidArgument,
			}
		}
		rs, cs, err := cellSpans(c)
		if err != nil {
			return 0, 0, err
		}
		if c.Row > tableMaxInt()-rs || c.Col > tableMaxInt()-cs {
			return 0, 0, &OperationError{
				Op: "Slide.AddTable", Message: "cell span overflows grid bounds", Err: ErrInvalidArgument,
			}
		}
		if end := c.Row + rs; end > rows {
			rows = end
		}
		if end := c.Col + cs; end > cols {
			cols = end
		}
	}
	if rows == 0 || cols == 0 {
		return 0, 0, &OperationError{
			Op: "Slide.AddTable", Message: "at least one cell is required", Err: ErrInvalidArgument,
		}
	}
	return rows, cols, nil
}

func cellSpans(c *CellSpec) (rowSpan, colSpan int, err error) {
	if c.RowSpan < 0 || c.ColSpan < 0 {
		return 0, 0, &OperationError{
			Op:      "Slide.AddTable",
			Message: fmt.Sprintf("cell (%d,%d) has negative span %dx%d", c.Row, c.Col, c.RowSpan, c.ColSpan),
			Err:     ErrInvalidArgument,
		}
	}
	rowSpan, colSpan = c.RowSpan, c.ColSpan
	if rowSpan == 0 {
		rowSpan = 1
	}
	if colSpan == 0 {
		colSpan = 1
	}
	return rowSpan, colSpan, nil
}

func tableMaxInt() int { return int(^uint(0) >> 1) }

func tableAxisSizes(total int64, n int, explicit []int64, name string) ([]int64, error) {
	if len(explicit) > 0 && len(explicit) != n {
		return nil, &OperationError{
			Op:      "Slide.AddTable",
			Message: fmt.Sprintf("%s length %d does not match count %d", name, len(explicit), n),
			Err:     ErrInvalidArgument,
		}
	}
	out := make([]int64, n)
	if len(explicit) == n {
		copy(out, explicit)
		return out, nil
	}
	base := total / int64(n)
	rem := total % int64(n)
	for i := range out {
		out[i] = base
		if int64(i) < rem {
			out[i]++
		}
	}
	return out, nil
}

func writeStructuredCell(b *strings.Builder, layout tableBuildLayout, row, col int) error {
	owner := layout.owner[row][col]
	if owner == nil {
		return writeTableCell(b, "", "", "")
	}
	if layout.anchors[row][col] == owner {
		attrs := ""
		if owner.ColSpan > 1 {
			attrs += ` gridSpan="` + strconv.Itoa(owner.ColSpan) + `"`
		}
		if owner.RowSpan > 1 {
			attrs += ` rowSpan="` + strconv.Itoa(owner.RowSpan) + `"`
		}
		tcPr, err := buildCellProps(*owner)
		if err != nil {
			return err
		}
		return writeTableCell(b, owner.Text, attrs, tcPr)
	}
	attrs := ""
	if col > owner.Col {
		attrs += ` hMerge="1"`
	}
	if row > owner.Row {
		attrs += ` vMerge="1"`
	}
	return writeTableCell(b, "", attrs, "")
}

func buildCellProps(c CellSpec) (string, error) {
	var attrs, children strings.Builder
	if c.Anchor != "" {
		switch c.Anchor {
		case "t", "ctr", "b", "just", "dist":
			attrs.WriteString(` anchor="` + c.Anchor + `"`)
		default:
			return "", &OperationError{
				Op: "Slide.AddTable", Message: "invalid cell anchor " + strconv.Quote(c.Anchor), Err: ErrInvalidArgument,
			}
		}
	}
	for _, m := range []struct {
		name string
		v    EMU
	}{{"marL", c.Margins.L}, {"marT", c.Margins.T}, {"marR", c.Margins.R}, {"marB", c.Margins.B}} {
		if m.v < 0 {
			return "", &OperationError{
				Op: "Slide.AddTable", Message: "cell margin must be >= 0", Err: ErrInvalidArgument,
			}
		}
		if m.v > 0 {
			attrs.WriteString(` ` + m.name + `="` + intString64(int64(m.v)) + `"`)
		}
	}
	for _, side := range []struct {
		name string
		b    *BorderSpec
	}{{"lnL", c.Borders.Left}, {"lnR", c.Borders.Right}, {"lnT", c.Borders.Top}, {"lnB", c.Borders.Bottom},
		{"lnTlToBr", c.Borders.TlToBr}, {"lnBlToTr", c.Borders.BlToTr}} {
		if side.b == nil {
			continue
		}
		s, err := borderLineXML(side.name, *side.b)
		if err != nil {
			return "", err
		}
		children.WriteString(s)
	}
	if c.Fill != nil {
		s, err := solidFillXML(c.Fill.Color)
		if err != nil {
			return "", err
		}
		children.WriteString(s)
	}
	if attrs.Len() == 0 && children.Len() == 0 {
		return "", nil
	}
	if children.Len() == 0 {
		return `<a:tcPr` + attrs.String() + `/>`, nil
	}
	return `<a:tcPr` + attrs.String() + `>` + children.String() + `</a:tcPr>`, nil
}

func borderLineXML(tag string, b BorderSpec) (string, error) {
	return borderLineXMLOp("Slide.AddTable", tag, b)
}

func borderLineXMLOp(op, tag string, b BorderSpec) (string, error) {
	if b.Width < 0 {
		return "", &OperationError{
			Op: op, Message: "border width must be >= 0", Err: ErrInvalidArgument,
		}
	}
	attrs := ""
	if b.Width > 0 {
		attrs = ` w="` + intString64(int64(b.Width)) + `"`
	}
	var inner strings.Builder
	if b.Color.RGB != "" || b.Color.Scheme != "" {
		s, err := solidFillXMLOp(op, b.Color)
		if err != nil {
			return "", err
		}
		inner.WriteString(s)
	}
	if b.Dash != "" && b.Dash != "solid" {
		if !validPresetName(b.Dash) {
			return "", &OperationError{
				Op: op, Message: "invalid border dash " + strconv.Quote(b.Dash), Err: ErrInvalidArgument,
			}
		}
		inner.WriteString(`<a:prstDash val="` + b.Dash + `"/>`)
	}
	if inner.Len() == 0 {
		return `<a:` + tag + attrs + `/>`, nil
	}
	return `<a:` + tag + attrs + `>` + inner.String() + `</a:` + tag + `>`, nil
}

func solidFillXML(c ColorSpec) (string, error) {
	return solidFillXMLOp("Slide.AddTable", c)
}

func solidFillXMLOp(op string, c ColorSpec) (string, error) {
	if c.RGB != "" && c.Scheme != "" {
		return "", &OperationError{
			Op: op, Message: "color must set either RGB or Scheme, not both", Err: ErrInvalidArgument,
		}
	}
	if c.RGB != "" {
		rgb := strings.ToUpper(c.RGB)
		if !validHexRGB(rgb) {
			return "", &OperationError{
				Op: op, Message: "invalid RGB color " + strconv.Quote(c.RGB), Err: ErrInvalidArgument,
			}
		}
		return `<a:solidFill><a:srgbClr val="` + rgb + `"/></a:solidFill>`, nil
	}
	if c.Scheme != "" {
		if !validPresetName(c.Scheme) {
			return "", &OperationError{
				Op: op, Message: "invalid scheme color " + strconv.Quote(c.Scheme), Err: ErrInvalidArgument,
			}
		}
		return `<a:solidFill><a:schemeClr val="` + c.Scheme + `"/></a:solidFill>`, nil
	}
	return "", &OperationError{
		Op: op, Message: "empty color", Err: ErrInvalidArgument,
	}
}

func validHexRGB(s string) bool {
	if len(s) != 6 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
