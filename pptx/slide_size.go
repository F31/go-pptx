package pptx

import (
	"strconv"

	textpkg "github.com/F31/go-pptx/v2/internal/document/text"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// SlideSize 是幻灯片画布尺寸（EMU）。默认模板为 12192000×6858000（16:9）。
//
// Stable: 字段集在 v2.2 后保持稳定；仅允许追加新字段。
type SlideSize struct {
	Width  EMU
	Height EMU
}

// SlideSize 返回 presentation.xml 中 p:sldSz 的尺寸。缺失时返回默认
// 16:9 尺寸；属性存在但无法解析时返回 ErrMalformedPackage。
func (p *Presentation) SlideSize() (SlideSize, error) {
	def := SlideSize{Width: 12192000, Height: 6858000}
	if p.closed {
		return SlideSize{}, Annotate(ErrClosed, "Presentation.SlideSize")
	}
	doc, err := p.presentationDoc()
	if err != nil {
		return SlideSize{}, Annotate(err, "Presentation.SlideSize")
	}
	n := firstChildOfLocal(doc, doc.Root(), nsPresentationML, "sldSz")
	if n == nil {
		return def, nil
	}
	cx, okX := n.Attr("", "cx")
	cy, okY := n.Attr("", "cy")
	if !okX || !okY {
		return SlideSize{}, &OperationError{
			Op: "Presentation.SlideSize", Part: string(p.main),
			Message: "p:sldSz missing cx/cy", Err: ErrMalformedPackage,
		}
	}
	w, errX := strconv.ParseInt(cx, 10, 64)
	h, errY := strconv.ParseInt(cy, 10, 64)
	if errX != nil || errY != nil || w <= 0 || h <= 0 {
		return SlideSize{}, &OperationError{
			Op: "Presentation.SlideSize", Part: string(p.main),
			Message: "p:sldSz has invalid cx/cy", Err: ErrMalformedPackage,
		}
	}
	return SlideSize{Width: EMU(w), Height: EMU(h)}, nil
}

// applySlideSizeToParts 在 New 构造阶段写入自定义 p:sldSz。
func applySlideSizeToParts(parts map[PartName][]byte, size SlideSize) error {
	if err := validateSlideSize(size); err != nil {
		return err
	}
	name := PartName("/ppt/presentation.xml")
	if !name.Valid() {
		return &OperationError{Op: "Presentation.New", Message: "invalid presentation part name", Err: ErrInvalidArgument}
	}
	data := parts[name]
	doc, err := xmlstore.Index(data)
	if err != nil {
		return &OperationError{Op: "Presentation.New", Part: string(name), Message: "presentation.xml is not well-formed", Err: mapXMLError(err)}
	}
	root := doc.Root()
	if lst := firstChildOfLocal(doc, root, nsPresentationML, "sldIdLst"); lst != nil && len(lst.Children) > 0 {
		return &OperationError{
			Op: "Presentation.New", Part: string(name),
			Message: "cannot change slide size after slides exist", Err: ErrUnsupportedEdit,
		}
	}
	sz := firstChildOfLocal(doc, root, nsPresentationML, "sldSz")
	typ := slideSizeType(size)
	if sz == nil {
		frag := `<p:sldSz cx="` + strconv.FormatInt(int64(size.Width), 10) + `" cy="` + strconv.FormatInt(int64(size.Height), 10) + `" type="` + typ + `"/>`
		var anchor *xmlstore.NodeRecord
		for _, want := range []string{"sldIdLst", "handoutMasterIdLst", "notesMasterIdLst", "sldMasterIdLst"} {
			if a := firstChildOfLocal(doc, root, nsPresentationML, want); a != nil {
				anchor = a
				break
			}
		}
		var patch xmlstore.SpanPatch
		if anchor != nil {
			patch, err = xmlstore.InsertAfter(anchor, []byte(frag))
		} else if first := firstChildOfLocal(doc, root, nsPresentationML, "notesSz"); first != nil {
			patch, err = xmlstore.InsertBefore(first, []byte(frag))
		} else {
			patch, err = xmlstore.AppendChild(root, []byte(frag))
		}
		if err != nil {
			return &OperationError{Op: "Presentation.New", Message: "cannot insert p:sldSz", Err: mapXMLError(err)}
		}
		out, err := xmlstore.ApplyPatches(data, []xmlstore.SpanPatch{patch})
		if err != nil {
			return &OperationError{Op: "Presentation.New", Message: "cannot write p:sldSz", Err: mapXMLError(err)}
		}
		parts[name] = out
		return nil
	}
	var patches []xmlstore.SpanPatch
	if pat, err := textpkg.SetAttrPatch(sz, "cx", strconv.FormatInt(int64(size.Width), 10), "p"); err != nil {
		return err
	} else if pat != nil {
		patches = append(patches, *pat)
	}
	if pat, err := textpkg.SetAttrPatch(sz, "cy", strconv.FormatInt(int64(size.Height), 10), "p"); err != nil {
		return err
	} else if pat != nil {
		patches = append(patches, *pat)
	}
	if pat, err := textpkg.SetAttrPatch(sz, "type", typ, "p"); err != nil {
		return err
	} else if pat != nil {
		patches = append(patches, *pat)
	}
	if len(patches) == 0 {
		return nil
	}
	out, err := xmlstore.ApplyPatches(data, patches)
	if err != nil {
		return &OperationError{Op: "Presentation.New", Message: "cannot write p:sldSz", Err: mapXMLError(err)}
	}
	parts[name] = out
	return nil
}

func validateSlideSize(s SlideSize) error {
	const min, max = 914400, 51206400
	if s.Width < min || s.Width > max || s.Height < min || s.Height > max {
		return &OperationError{
			Op: "Presentation.New", Message: "slide size outside 1..56 inches", Err: ErrOutOfRange,
		}
	}
	return nil
}

func slideSizeType(s SlideSize) string {
	switch {
	case s.Width == 12192000 && s.Height == 6858000:
		return "screen16x9"
	case s.Width == 9144000 && s.Height == 6858000:
		return "screen4x3"
	case s.Width == 10692000 && s.Height == 7560000:
		return "A4"
	case s.Width == 7560000 && s.Height == 10692000:
		return "A4"
	default:
		return "custom"
	}
}

// firstChildOfLocal 返回 root 下指定命名空间/本地名的首个直接子元素。
func firstChildOfLocal(doc *xmlstore.XMLDocument, root *xmlstore.NodeRecord, ns, local string) *xmlstore.NodeRecord {
	if doc == nil || root == nil {
		return nil
	}
	return xmlstore.ChildOfKind(doc, root, ns, local, 0)
}
