package pptx

import "fmt"

// Stable: BorderSpec 描述单元格单条边框的写入样式。
//
// Color 为空时只写线宽/线型，由渲染器使用默认线色；Width 为 0 时省略 w
// 属性（hairline）。Dash 为空或 "solid" 时省略 a:prstDash。
type BorderSpec struct {
	Width EMU
	Color ColorSpec
	Dash  string
}

// Stable: CellBordersSpec 是单元格四向及两条对角线边框声明；nil 表示该边不写。
type CellBordersSpec struct {
	Left   *BorderSpec
	Right  *BorderSpec
	Top    *BorderSpec
	Bottom *BorderSpec
	// TlToBr 是从左上到右下的对角线（a:lnTlToBr）。
	TlToBr *BorderSpec
	// BlToTr 是从左下到右上的对角线（a:lnBlToTr）。
	BlToTr *BorderSpec
}

// Stable: CellFillSpec 是单元格纯色填充声明。
type CellFillSpec struct {
	Color ColorSpec
}

// Stable: CellMargins 是单元格内边距（EMU）；零值表示省略该属性。
type CellMargins struct {
	L, T, R, B EMU
}

// Stable: CellSpec 是创建表格时的结构化单元格定义（TABLE-02）。
//
// Row/Col 为 0-based 锚点坐标；RowSpan/ColSpan 为 0 时按 1 处理。
// 未覆盖的格位自动补空单元格。TableSpec.Cells 与 Rows 互斥。
type CellSpec struct {
	Row, Col         int
	RowSpan, ColSpan int
	Text             string
	Fill             *CellFillSpec
	Borders          CellBordersSpec
	Margins          CellMargins
	Anchor           string
}

// Stable: GridEdge 描述一条几何边及其归属样式。
//
// Vertical=true 时，Index 是纵向边界索引（0..Cols），From/To 是行区间
// [From, To)；Vertical=false 时，Index 是横向边界索引（0..Rows），
// From/To 是列区间 [From, To)。
type GridEdge struct {
	Vertical bool
	Index    int
	From, To int
	Border   BorderSpec
}

// Stable: GridBorders 是 AssignGridBorders 的输出矩阵。
//
// At 返回指定格位的边框声明；越界返回零值。返回值为副本，其中
// *BorderSpec 指针只读。
type GridBorders struct {
	Rows, Cols int
	cells      []CellBordersSpec
}

// At 返回 (row, col) 的边框声明；越界返回零值。
func (g GridBorders) At(row, col int) CellBordersSpec {
	if row < 0 || row >= g.Rows || col < 0 || col >= g.Cols {
		return CellBordersSpec{}
	}
	return g.cells[row*g.Cols+col]
}

// AssignGridBorders 按边界索引约定把每条几何边分配给唯一单元格。
//
// 约定（0-based）：
//   - 纵向边界 0 归首列左边，Cols 归末列右边；
//   - 内部纵向边界 c 归右侧单元格的左边（c 为奇数），否则归左侧单元格的右边；
//   - 横向边界 0 归首行顶边，Rows 归末行底边；
//   - 内部横向边界 r 归下方单元格（第 r 行）的顶边。
//
// 每条边界线段必须恰好声明一次；重复或越界返回 ErrValidationFailed。
// 输入每种几何边只携带一个样式，避免双写；两侧样式合并策略不在首版范围。
func AssignGridBorders(rows, cols int, edges []GridEdge) (GridBorders, error) {
	if rows <= 0 || cols <= 0 {
		return GridBorders{}, &OperationError{
			Op:      "AssignGridBorders",
			Message: fmt.Sprintf("grid must be positive, got %dx%d", rows, cols),
			Err:     ErrInvalidArgument,
		}
	}
	g := GridBorders{Rows: rows, Cols: cols, cells: make([]CellBordersSpec, rows*cols)}
	seenV := make([]bool, (cols+1)*rows)
	seenH := make([]bool, (rows+1)*cols)
	for _, e := range edges {
		if e.Vertical {
			if e.Index < 0 || e.Index > cols || e.From < 0 || e.To > rows || e.From >= e.To {
				return GridBorders{}, edgeError("vertical", e, rows, cols)
			}
			for r := e.From; r < e.To; r++ {
				key := e.Index*rows + r
				if seenV[key] {
					return GridBorders{}, duplicateEdgeError("vertical", e.Index, r)
				}
				seenV[key] = true
				switch {
				case e.Index == 0:
					g.cells[r*cols].Left = borderPtr(e.Border)
				case e.Index == cols:
					g.cells[r*cols+cols-1].Right = borderPtr(e.Border)
				case e.Index%2 == 1:
					g.cells[r*cols+e.Index].Left = borderPtr(e.Border)
				default:
					g.cells[r*cols+e.Index-1].Right = borderPtr(e.Border)
				}
			}
			continue
		}
		if e.Index < 0 || e.Index > rows || e.From < 0 || e.To > cols || e.From >= e.To {
			return GridBorders{}, edgeError("horizontal", e, rows, cols)
		}
		for c := e.From; c < e.To; c++ {
			key := e.Index*cols + c
			if seenH[key] {
				return GridBorders{}, duplicateEdgeError("horizontal", e.Index, c)
			}
			seenH[key] = true
			switch {
			case e.Index == 0:
				g.cells[c].Top = borderPtr(e.Border)
			case e.Index == rows:
				g.cells[(rows-1)*cols+c].Bottom = borderPtr(e.Border)
			default:
				g.cells[e.Index*cols+c].Top = borderPtr(e.Border)
			}
		}
	}
	return g, nil
}

func borderPtr(b BorderSpec) *BorderSpec {
	v := b
	return &v
}

func edgeError(axis string, e GridEdge, rows, cols int) error {
	return &OperationError{
		Op: "AssignGridBorders",
		Message: fmt.Sprintf("%s edge index=%d range=[%d,%d) outside grid %dx%d",
			axis, e.Index, e.From, e.To, rows, cols),
		Err: ErrValidationFailed,
	}
}

func duplicateEdgeError(axis string, index, pos int) error {
	return &OperationError{
		Op:      "AssignGridBorders",
		Message: fmt.Sprintf("%s edge index=%d position=%d declared more than once", axis, index, pos),
		Err:     ErrValidationFailed,
	}
}

// ApplyToCells 把几何边归属应用到结构化单元格列表，返回新切片。
//
// 对每个 CellSpec 按其 RowSpan/ColSpan 取外边界；合并区内部边被忽略。
// 若同一外边界由多段组成，要求各段样式一致（不同宽度时取更宽者）；任一段
// 缺失则保留单元格原有该侧声明。nil 的归属不会清空调用方已设置的边框。
//
// 这是 TABLE-02a 与 TABLE-02 合并单元格配合使用的便捷入口；未合并的
// 1x1 单元格等价于直接使用 At(row,col)。
func (g GridBorders) ApplyToCells(cells []CellSpec) []CellSpec {
	out := make([]CellSpec, len(cells))
	copy(out, cells)
	for i := range out {
		c := &out[i]
		rowSpan, colSpan := applySpans(c)
		if c.Row < 0 || c.Col < 0 || c.Row >= g.Rows || c.Col >= g.Cols {
			continue
		}
		r1 := c.Row + rowSpan
		c1 := c.Col + colSpan
		if r1 > g.Rows {
			r1 = g.Rows
		}
		if c1 > g.Cols {
			c1 = g.Cols
		}
		if b := mergeVertical(g, c.Row, r1, c.Col, func(x CellBordersSpec) *BorderSpec { return x.Left }); b != nil {
			c.Borders.Left = b
		}
		if b := mergeVertical(g, c.Row, r1, c1-1, func(x CellBordersSpec) *BorderSpec { return x.Right }); b != nil {
			c.Borders.Right = b
		}
		if b := mergeHorizontal(g, c.Col, c1, c.Row, func(x CellBordersSpec) *BorderSpec { return x.Top }); b != nil {
			c.Borders.Top = b
		}
		if b := mergeHorizontal(g, c.Col, c1, r1-1, func(x CellBordersSpec) *BorderSpec { return x.Bottom }); b != nil {
			c.Borders.Bottom = b
		}
	}
	return out
}

func applySpans(c *CellSpec) (rowSpan, colSpan int) {
	rowSpan, colSpan = c.RowSpan, c.ColSpan
	if rowSpan < 1 {
		rowSpan = 1
	}
	if colSpan < 1 {
		colSpan = 1
	}
	return rowSpan, colSpan
}

func mergeVertical(g GridBorders, r0, r1, col int, pick func(CellBordersSpec) *BorderSpec) *BorderSpec {
	var best *BorderSpec
	for r := r0; r < r1; r++ {
		b := pick(g.At(r, col))
		if b == nil {
			return nil
		}
		if best == nil || b.Width > best.Width {
			best = b
		}
	}
	if best == nil {
		return nil
	}
	return borderPtr(*best)
}

func mergeHorizontal(g GridBorders, c0, c1, row int, pick func(CellBordersSpec) *BorderSpec) *BorderSpec {
	var best *BorderSpec
	for c := c0; c < c1; c++ {
		b := pick(g.At(row, c))
		if b == nil {
			return nil
		}
		if best == nil || b.Width > best.Width {
			best = b
		}
	}
	if best == nil {
		return nil
	}
	return borderPtr(*best)
}
