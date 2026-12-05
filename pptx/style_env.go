package pptx

import (
	"github.com/F31/go-pptx/v2/internal/document/style"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// 本文件是 STYLE-01 的**样式环境**：styleEnv（slide→layout→master→theme 链）
// 与主题/关系解析（Presentation.styleEnv/themeOf/relsOf）。

// styleEnv 沿真实关系图解析样式链（读取视图，含已提交 rels 补丁）：
// slide → slideLayout → slideMaster → theme；notesSlide → notesMaster → theme。
// v2.0：解析逻辑在 internal/document/style，此处为薄委托。
func (p *Presentation) styleEnv(part opc.PartName) (*style.Env, error) {
	if e, ok := p.styleEnvCache[part]; ok {
		return e.env, nil
	}
	env, err := style.ResolveEnv(part, p.relsOf)
	if err != nil {
		return nil, err
	}
	p.styleEnvCache[part] = &styleEnvEntry{env: env}
	return env, nil
}

// styleDocs 返回基于当前包状态的主题链文档源（v2.0 起注入 internal
// 解析器使用：style.DocFunc；文档不可达时返回 nil）。
func (p *Presentation) styleDocs() style.DocFunc {
	return func(part opc.PartName) *xmlstore.XMLDocument {
		d, err := p.docOf(part)
		if err != nil {
			return nil
		}
		return d
	}
}

// relsOf 返回 Part 的当前关系（读取视图：已提交 rels 补丁优先，其次
// 包内关系流）。返回 (nil, false, nil) 表示无关系流。补丁关系流畸形
// 时报错（不静默）。
func (p *Presentation) relsOf(part opc.PartName) ([]*opc.Relationship, bool, error) {
	if e, ok := p.relsCache[part]; ok {
		return e.rels, e.ok, nil
	}
	rp := relsPart(part)
	var data []byte
	if b, ok := p.overrides[rp]; ok {
		data = b
	} else if p.pk.HasPart(rp) {
		var err error
		data, err = p.partBytes(rp)
		if err != nil {
			return nil, false, err
		}
	} else {
		p.relsCache[part] = &relsEntry{}
		return nil, false, nil
	}
	set, err := opc.ParseRelationships(part, data)
	if err != nil {
		return nil, false, &OperationError{
			Op: "style", Part: string(rp),
			Message: "relationships stream is malformed", Err: err,
		}
	}
	rels := set.All()
	p.relsCache[part] = &relsEntry{rels: rels, ok: true}
	return rels, true, nil
}
