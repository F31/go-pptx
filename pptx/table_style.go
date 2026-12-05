package pptx

// 本文件是 TABLE-01 的表格样式访问器薄委托（v2.0 域搬迁）：解析已迁至
// internal/document/style 的 ResolveEffectiveCellStyle / ParseToggle /
// TablePrNode。保留根包接线：tableStyles.xml 定位（tblStyleLstDoc）与
// 表格几何（tableGeom，依赖 buildTableGrid）。

import (
	"strings"

	"github.com/F31/go-pptx/v2/internal/document/style"
	tablepkg "github.com/F31/go-pptx/v2/internal/document/table"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// relTableStyles 是 presentation → tableStyles.xml 的关系类型。
const relTableStyles = opc.RelTypePrefix + "tableStyles"

// StyleID 返回表格样式 ID（a:tblPr@tableStyleId）；未设置返回空串。
func (t *TableShape) StyleID() (string, error) {
	doc, tbl, err := t.locateTbl()
	if err != nil {
		return "", Annotate(err, "TableShape.StyleID")
	}
	pr := style.TablePrNode(doc, tbl)
	if pr == nil {
		return "", nil
	}
	return style.TableStyleID(doc, pr), nil
}

// StyleFlags 返回表格级区域开关的三态值。
func (t *TableShape) StyleFlags() (TableStyleFlags, error) {
	var f TableStyleFlags
	doc, tbl, err := t.locateTbl()
	if err != nil {
		return f, Annotate(err, "TableShape.StyleFlags")
	}
	pr := style.TablePrNode(doc, tbl)
	if pr == nil {
		return f, nil
	}
	f.FirstRow = style.ParseToggle(pr.Attr("", "firstRow"))
	f.BandRow = style.ParseToggle(pr.Attr("", "bandRow"))
	f.LastRow = style.ParseToggle(pr.Attr("", "lastRow"))
	f.FirstCol = style.ParseToggle(pr.Attr("", "firstCol"))
	f.BandCol = style.ParseToggle(pr.Attr("", "bandCol"))
	f.LastCol = style.ParseToggle(pr.Attr("", "lastCol"))
	return f, nil
}

// tblStyleLstDoc 返回 tableStyles.xml 的文档（可选 Part；缺失返回
// nil，不报错）。
func (p *Presentation) tblStyleLstDoc() (*xmlstore.XMLDocument, opc.PartName, error) {
	rels, ok, err := p.relsOf(p.main)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", nil
	}
	for _, rel := range rels {
		if rel.Mode == opc.TargetInternal && rel.Type == relTableStyles {
			doc, err := p.docOf(rel.TargetPart)
			if err != nil {
				if errIsNotFound(err) {
					return nil, "", nil
				}
				return nil, "", err
			}
			return doc, rel.TargetPart, nil
		}
	}
	return nil, "", nil
}

// tableGeom 返回单元格所在表格的行数、列数与样式开关（读取失败时
// 返回保守值，不影响样式解析主流程）。
func (p *Presentation) tableGeom(doc *xmlstore.XMLDocument, tc *xmlstore.NodeRecord) (rows, cols int, flags TableStyleFlags) {
	tbl := style.AncestorOf(doc, tc, nsDrawingML, "tbl")
	if tbl == nil {
		return 0, 0, flags
	}
	g, err := tablepkg.BuildGrid(doc, tbl)
	if err != nil {
		return 0, 0, flags
	}
	if pr := style.TablePrNode(doc, tbl); pr != nil {
		flags.FirstRow = style.ParseToggle(pr.Attr("", "firstRow"))
		flags.BandRow = style.ParseToggle(pr.Attr("", "bandRow"))
		flags.LastRow = style.ParseToggle(pr.Attr("", "lastRow"))
		flags.FirstCol = style.ParseToggle(pr.Attr("", "firstCol"))
		flags.BandCol = style.ParseToggle(pr.Attr("", "bandCol"))
		flags.LastCol = style.ParseToggle(pr.Attr("", "lastCol"))
	}
	return g.Rows(), g.Cols, flags
}

// EffectiveCellStyle 解析单元格的有效样式（§9.1）。
//
// 来源优先级：单元格显式覆盖（a:tcPr）→ 表格样式库命中区域部分
// （tableStyles.xml）→ 未定义（Resolved=false + 诊断，不臆造内置样式
// 映射）。错误仅在文档关闭/句柄失效/结构异常时返回；样式级解析不足
// 通过字段与诊断表达。
func (c *Cell) EffectiveCellStyle() (EffectiveCellStyle, []Diagnostic, error) {
	var out EffectiveCellStyle
	doc, tc, err := c.locate()
	if err != nil {
		return out, nil, Annotate(err, "Cell.EffectiveCellStyle")
	}
	env, err := c.p.styleEnv(c.part)
	if err != nil {
		return out, nil, Annotate(err, "Cell.EffectiveCellStyle")
	}
	var styleDoc *xmlstore.XMLDocument
	if sdoc, _, err := c.p.tblStyleLstDoc(); err == nil {
		styleDoc = sdoc
	}
	ctx := style.CellStyleCtx{
		Env:      env,
		Docs:     c.p.styleDocs(),
		StyleDoc: styleDoc,
		Part:     string(c.part),
		Geom:     c.p.tableGeom,
	}
	out, diags := style.ResolveEffectiveCellStyle(doc, tc, c.row, c.col, ctx)
	return out, diags, nil
}

// EffectiveCellStyles 批量解析整张表的有效样式：tableStyles.xml、样式环境、
// 逻辑网格与表格开关只加载一次，避免逐 Cell.EffectiveCellStyle 重复解析。
// 返回 [行][列] 的样式与诊断；空/缺失格位保留零值。
func (t *TableShape) EffectiveCellStyles() ([][]EffectiveCellStyle, [][][]Diagnostic, error) {
	doc, tbl, err := t.locateTbl()
	if err != nil {
		return nil, nil, Annotate(err, "TableShape.EffectiveCellStyles")
	}
	env, err := t.p.styleEnv(t.part)
	if err != nil {
		return nil, nil, Annotate(err, "TableShape.EffectiveCellStyles")
	}
	grid, err := tablepkg.BuildGrid(doc, tbl)
	if err != nil {
		return nil, nil, Annotate(err, "TableShape.EffectiveCellStyles")
	}
	var styleDoc *xmlstore.XMLDocument
	if sdoc, _, err := t.p.tblStyleLstDoc(); err == nil {
		styleDoc = sdoc
	}
	flags := TableStyleFlags{}
	if pr := style.TablePrNode(doc, tbl); pr != nil {
		flags.FirstRow = style.ParseToggle(pr.Attr("", "firstRow"))
		flags.BandRow = style.ParseToggle(pr.Attr("", "bandRow"))
		flags.LastRow = style.ParseToggle(pr.Attr("", "lastRow"))
		flags.FirstCol = style.ParseToggle(pr.Attr("", "firstCol"))
		flags.BandCol = style.ParseToggle(pr.Attr("", "bandCol"))
		flags.LastCol = style.ParseToggle(pr.Attr("", "lastCol"))
	}
	geom := func(*xmlstore.XMLDocument, *xmlstore.NodeRecord) (int, int, TableStyleFlags) {
		return grid.Rows(), grid.Cols, flags
	}
	ctx := style.CellStyleCtx{
		Env:      env,
		Docs:     t.p.styleDocs(),
		StyleDoc: styleDoc,
		Part:     string(t.part),
		Geom:     geom,
	}
	out := make([][]EffectiveCellStyle, grid.Rows())
	diags := make([][][]Diagnostic, grid.Rows())
	for r := 0; r < grid.Rows(); r++ {
		out[r] = make([]EffectiveCellStyle, grid.Cols)
		diags[r] = make([][]Diagnostic, grid.Cols)
		for c := 0; c < grid.Cols; c++ {
			slot := grid.At(r, c)
			if slot == nil {
				continue
			}
			out[r][c], diags[r][c] = style.ResolveEffectiveCellStyle(doc, slot.TC, r, c, ctx)
		}
	}
	return out, diags, nil
}

// SetStyleID 设置表格样式 ID（a:tblPr/a:tableStyleId 文本）。
// 空串清除现有样式 ID（同时清理旧样本的 a:tblPr@tableStyleId）。
// 非空时要求 38 字符 GUID 形式（含花括号），否则返回 ErrInvalidArgument。
func (t *TableShape) SetStyleID(id string) error {
	const op = "TableShape.SetStyleID"
	if id != "" && !validTableStyleGUID(id) {
		return &OperationError{Op: op, Message: "invalid table style GUID " + id, Err: ErrInvalidArgument}
	}
	doc, tbl, err := t.locateTbl()
	if err != nil {
		return Annotate(err, op)
	}
	pr := style.TablePrNode(doc, tbl)
	if pr == nil {
		if id == "" {
			return nil
		}
		frag := buildTablePrFragment(TableStyleFlags{}, id)
		anchor := firstTablePrAnchor(doc, tbl)
		p, err := insertBeforeTableAnchor(tbl, anchor, frag)
		if err != nil {
			return Annotate(err, op)
		}
		return t.apply([]xmlstore.SpanPatch{p}, op)
	}
	child := childOfKind(doc, pr, nsDrawingML, "tableStyleId", 0)
	_, hasAttr := pr.Attr("", "tableStyleId")
	if pr.SelfClosing() {
		frag := buildTablePrFragment(tableFlagsOf(pr), id)
		return t.apply([]xmlstore.SpanPatch{{
			Start: pr.Source.Start, End: pr.Source.End,
			Replacement: []byte(frag), Desc: "set table style id",
		}}, op)
	}
	var patches []xmlstore.SpanPatch
	if hasAttr {
		tag, err := tablePrStartTag(pr, nil, true)
		if err != nil {
			return Annotate(err, op)
		}
		patches = append(patches, xmlstore.SpanPatch{
			Start: pr.Source.Start, End: pr.OpenEnd,
			Replacement: []byte(tag), Desc: "drop legacy tableStyleId attr",
		})
	}
	switch {
	case id == "" && child != nil:
		patches = append(patches, xmlstore.SpanPatch{
			Start: child.Source.Start, End: child.Source.End, Desc: "remove table style id",
		})
	case id != "" && child == nil:
		frag := `<a:tableStyleId>` + id + `</a:tableStyleId>`
		p, err := xmlstore.AppendChild(pr, []byte(frag))
		if err != nil {
			return Annotate(err, op)
		}
		patches = append(patches, p)
	case id != "" && child != nil:
		if child.SelfClosing() {
			patches = append(patches, xmlstore.SpanPatch{
				Start: child.Source.Start, End: child.Source.End,
				Replacement: []byte(`<a:tableStyleId>` + id + `</a:tableStyleId>`),
				Desc:        "set table style id",
			})
		} else {
			p, err := xmlstore.NewTextPatch(child.OpenEnd, child.CloseStart, id)
			if err != nil {
				return Annotate(err, op)
			}
			patches = append(patches, p)
		}
	}
	return t.apply(patches, op)
}

// SetStyleFlags 设置表格级区域开关（firstRow/lastRow/firstCol/lastCol/
// bandRow/bandCol）。ToggleDefault 删除对应属性（沿用样式定义）。
func (t *TableShape) SetStyleFlags(f TableStyleFlags) error {
	const op = "TableShape.SetStyleFlags"
	doc, tbl, err := t.locateTbl()
	if err != nil {
		return Annotate(err, op)
	}
	pr := style.TablePrNode(doc, tbl)
	if pr == nil {
		if f == (TableStyleFlags{}) {
			return nil
		}
		frag := buildTablePrFragment(f, "")
		anchor := firstTablePrAnchor(doc, tbl)
		p, err := insertBeforeTableAnchor(tbl, anchor, frag)
		if err != nil {
			return Annotate(err, op)
		}
		return t.apply([]xmlstore.SpanPatch{p}, op)
	}
	tag, err := tablePrStartTag(pr, &f, false)
	if err != nil {
		return Annotate(err, op)
	}
	return t.apply([]xmlstore.SpanPatch{{
		Start: pr.Source.Start, End: pr.OpenEnd,
		Replacement: []byte(tag), Desc: "set table style flags",
	}}, op)
}

func tableFlagsOf(pr *xmlstore.NodeRecord) TableStyleFlags {
	var f TableStyleFlags
	if pr == nil {
		return f
	}
	f.FirstRow = style.ParseToggle(pr.Attr("", "firstRow"))
	f.BandRow = style.ParseToggle(pr.Attr("", "bandRow"))
	f.LastRow = style.ParseToggle(pr.Attr("", "lastRow"))
	f.FirstCol = style.ParseToggle(pr.Attr("", "firstCol"))
	f.BandCol = style.ParseToggle(pr.Attr("", "bandCol"))
	f.LastCol = style.ParseToggle(pr.Attr("", "lastCol"))
	return f
}

func firstTablePrAnchor(doc *xmlstore.XMLDocument, tbl *xmlstore.NodeRecord) *xmlstore.NodeRecord {
	for _, c := range tbl.Children {
		cn := doc.Node(c)
		if cn.Namespace == nsDrawingML && cn.Local() == "tblGrid" {
			return cn
		}
	}
	return nil
}

func insertBeforeTableAnchor(parent, anchor *xmlstore.NodeRecord, frag string) (xmlstore.SpanPatch, error) {
	if anchor != nil {
		return xmlstore.InsertBefore(anchor, []byte(frag))
	}
	return xmlstore.AppendChild(parent, []byte(frag))
}

func buildTablePrFragment(f TableStyleFlags, styleID string) string {
	var sb strings.Builder
	sb.WriteString(`<a:tblPr`)
	writeTableFlags(&sb, f)
	if styleID == "" {
		sb.WriteString(`/>`)
		return sb.String()
	}
	sb.WriteString(`><a:tableStyleId>` + styleID + `</a:tableStyleId></a:tblPr>`)
	return sb.String()
}

func tablePrStartTag(pr *xmlstore.NodeRecord, f *TableStyleFlags, dropStyleID bool) (string, error) {
	var sb strings.Builder
	sb.WriteString(`<` + pr.Name())
	for _, a := range pr.Attrs {
		local := a.Local()
		if dropStyleID && local == "tableStyleId" {
			continue
		}
		if f != nil && isTableFlag(local) {
			continue
		}
		esc, err := xmlstore.EscapeAttrValue(a.Value, '"')
		if err != nil {
			return "", err
		}
		sb.WriteString(` ` + a.RawName + `="` + esc + `"`)
	}
	if f != nil {
		writeTableFlags(&sb, *f)
	}
	if pr.SelfClosing() {
		sb.WriteString(`/>`)
	} else {
		sb.WriteString(`>`)
	}
	return sb.String(), nil
}

func isTableFlag(local string) bool {
	switch local {
	case "firstRow", "lastRow", "firstCol", "lastCol", "bandRow", "bandCol":
		return true
	}
	return false
}

func writeTableFlags(sb *strings.Builder, f TableStyleFlags) {
	for _, x := range []struct {
		name string
		val  StyleToggle
	}{
		{"firstRow", f.FirstRow},
		{"bandRow", f.BandRow},
		{"lastRow", f.LastRow},
		{"firstCol", f.FirstCol},
		{"bandCol", f.BandCol},
		{"lastCol", f.LastCol},
	} {
		switch x.val {
		case ToggleOn:
			sb.WriteString(` ` + x.name + `="1"`)
		case ToggleOff:
			sb.WriteString(` ` + x.name + `="0"`)
		}
	}
}
