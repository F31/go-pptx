// 本文件实现 AUDIO-01（方案 §21.1/§21.4）的音频嵌入与元数据：
//   - AddAudio 嵌入媒体 Part（MP3/WAV）+ 关系；图标/后备表示暂以
//     p:pic + audio:file 形式落 OOXML（PowerPoint 兼容）。
//   - AudioProfile 记录库创建音轨（TrackKey/Role/ShapeID/Version/
//     ContentSHA256）落自定义元数据 `/docProps/audio.xml` 与
//     `custom.xml` 同侧的私有命名空间扩展。
//   - AudioShape 句柄（AltText/IsDecorative/Source）。
//
// 已知约束（不在 AUDIO-01 范围）：
//   - AUDIO-02 SetPlayback 与计时树编辑（独立工作包）；
//   - AUDIO-03 PlanTimingSync/ApplyTimingPlan（独立工作包）；
//   - 客户端实测（PowerPoint/WPS 播放证据属闭环二验收）。
package pptx

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/F31/go-pptx/v2/internal/audioprobe"
	"github.com/F31/go-pptx/v2/internal/editplan"
	"github.com/F31/go-pptx/v2/internal/opc"
	"github.com/F31/go-pptx/v2/internal/xmlstore"
)

// ---------- 公共类型 ----------

// AudioRole 是音频在页面上的语义角色（方案 §21.1）。
type AudioRole int

const (
	// AudioRoleNarration 是讲解音轨，参与 PlanTimingSync 翻页计算。
	AudioRoleNarration AudioRole = iota
	// AudioRoleBackground 是背景音，不参与翻页计算。
	AudioRoleBackground
	// AudioRoleEffect 是音效，不参与翻页计算。
	AudioRoleEffect
)

func (r AudioRole) String() string {
	switch r {
	case AudioRoleNarration:
		return "narration"
	case AudioRoleBackground:
		return "background"
	case AudioRoleEffect:
		return "effect"
	}
	return fmt.Sprintf("AudioRole(%d)", int(r))
}

// AudioSpec 描述要嵌入或更新的音频。
//
// TrackKey 是调用方在当前文档内的稳定业务标识（同一 TrackKey 重复
// 合成走幂等路径，方案 §21.1/§21.4 AT-08）。Role/Source/Duration
// 必填；Duration 提供时优先（CallerProvided），缺失则由内部 probe 推导。
type AudioSpec struct {
	TrackKey string
	Role     AudioRole
	Source   MediaSource
	// X/Y/Width/Height（EMU）：音频形状在页面上的位置与尺寸（对应
	// p:spPr/a:xfrm 框）。全零时采用默认 914400×914400 EMU（1in×1in）
	// 并定位到**页面右下角**（距右/下边各 0.25in）——与 PowerPoint
	// 插入音频的习惯一致，避免不可见的 0×0 形状或遮挡正文。
	X, Y          int64
	Width, Height int64
	// Duration 可选：调用方已知时长。Set=false 时由 probe 解出；probe
	// 也无法解出返回 ErrDurationUnknown（同步与 AddAudio 均受影响）。
	Duration Optional[time.Duration]
}

// Stable: AudioShape 是页面音频形状的读侧句柄（实现 Shape 接口），
// 类比 TextFrame/Paragraph/TextRun 同级别核心入口型。0 公开字段
// （shapeNode + 私有 role/profile 仅用于构造期角色与媒体配置记录）——
// role/profile 不暴露给用户，访问走 Role() / Profile() 方法。句柄失效
// 语义由 shapeNode + STALE-GUARD 锁定。v1.x 内承诺：
//
//   - 类型签名不变；不新增/重命名/移除公开方法
//   - 现有方法签名与返回类型不变（Kind / Role / AudioSource / Profile /
//     SetPlayback 等）
//   - 仅允许追加新方法
//   - 句柄身份语义不变
//   - 实现 Shape 接口
type AudioShape struct {
	shapeNode
	role    AudioRole
	profile AudioProfile // 嵌入时的 Profile（AddAudio 写入；UpsertNarration 复用更新）
}

// Kind 返回形状类别：恒为 ShapeAudio（classifyShape 在读取时按
// blipFill 子树 a:audioFile 命中此值）。
func (a *AudioShape) Kind() ShapeKind { return ShapeAudio }

// Role 返回音频角色。
func (a *AudioShape) Role() AudioRole { return a.role }

// AudioSource 返回（嵌入时）经库重组后的媒体源（运行时回放探测）。
// 关闭文档后句柄失效。
func (a *AudioShape) AudioSource() (MediaSource, error) {
	if a.p == nil || a.p.closed {
		return nil, Annotate(ErrClosed, "AudioShape.AudioSource")
	}
	if a.profile.MediaPart == "" {
		return nil, Annotate(ErrNotFound, "AudioShape.AudioSource")
	}
	return sourceRef{part: a.profile.MediaPart, ct: audioCTForExt(extOfMedia(a.profile.MediaPart)), p: a.p}, nil
}

// Profile 返回本 shape 关联的 AudioProfile（库创建音轨）。
func (a *AudioShape) Profile() AudioProfile { return a.profile }

// extOfMedia 从 media part 提取扩展名（"." 之后）。
func extOfMedia(name opc.PartName) string {
	s := string(name)
	if i := strings.LastIndex(s, "."); i >= 0 {
		return s[i+1:]
	}
	return ""
}

// audioCTForExt 给出常见扩展 → Content Type。
func audioCTForExt(ext string) string {
	switch strings.ToLower(ext) {
	case "mp3":
		return "audio/mpeg"
	case "wav":
		return "audio/wav"
	}
	return "application/octet-stream"
}

// ---------- AddAudio ----------

// debugAddedParts 列出当前已添加/修改 Part（仅测试用）。
func (p *Presentation) debugAddedParts() []string {
	var out []string
	for name := range p.addedParts {
		out = append(out, string(name))
	}
	for name := range p.overrides {
		out = append(out, "patch:"+string(name))
	}
	return out
}

// PowerPoint 2010+ 用于把 p:pic 的 poster 图片与媒体文件关联的扩展与关系
// （ADR-027 续三）。缺 p14:media 时，含 poster 图标的 audio p:pic 会被
// PowerPoint 判为不可用（WPS 宽容）。
const (
	// nsPowerPoint2010 是 p14 命名空间前缀对应的 URI。
	nsPowerPoint2010 = "http://schemas.microsoft.com/office/powerpoint/2010/main"
	// relMedia2007 是 p14:media 引用的媒体关系类型（Microsoft 扩展命名空间，
	// 区别于标准 relMedia）。
	relMedia2007 = "http://schemas.microsoft.com/office/2007/relationships/media"
	// mediaExtURI 是承载 p14:media 的 p:ext@uri（PowerPoint 固定值）。
	mediaExtURI = "{DAA4B4D4-6D71-4841-9C94-3DE7FCFB9230}"
)

// AddAudio 在页面上嵌入音频：基于源字节探测类型与时长（若调用方未指定），// 创建媒体 Part 与页面关系，插入 p:pic 形式的音频形状，记录 AudioProfile。
//
// 同一 TrackKey 重复调用返回 ErrUnsupportedEdit（AT-08 语义由
// UpsertNarration 覆盖，AddAudio 仅处理"新增"语义）。
func (s *Slide) AddAudio(ctx context.Context, src MediaSource, spec AudioSpec) (*AudioShape, error) {
	if err := s.alive(); err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	if src == nil {
		return nil, Annotate(ErrInvalidArgument, "Slide.AddAudio src")
	}
	if spec.TrackKey == "" {
		return nil, &OperationError{Op: "Slide.AddAudio", Message: "TrackKey is required", Err: ErrInvalidArgument}
	}
	if strings.ContainsAny(spec.TrackKey, "/\\") {
		return nil, &OperationError{Op: "Slide.AddAudio", Message: "TrackKey contains path separator", Err: ErrInvalidArgument}
	}
	// 拒绝库已有重复 TrackKey（详见 AudioProfile 检查）。
	p := s.p
	existing := p.findAudioProfile(spec.TrackKey)
	if existing != nil {
		return nil, &OperationError{
			Op:      "Slide.AddAudio",
			Message: fmt.Sprintf("TrackKey %q already exists, use UpsertNarration to update", spec.TrackKey),
			Err:     ErrUnsupportedEdit,
		}
	}
	// 1) 暂存并探测媒体。
	data, err := readMedia(ctx, src)
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	if len(data) == 0 {
		return nil, &OperationError{Op: "Slide.AddAudio", Message: "empty audio bytes", Err: ErrInvalidArgument}
	}
	info, err := audioprobe.Probe(audioprobe.ProbeInput{
		Data:          data,
		Declared:      src.DeclaredType(),
		ContainerHint: hintFromName(slideMediaName(spec.TrackKey)),
	})
	if err != nil {
		return nil, Annotate(mapProbeError(err), "Slide.AddAudio")
	}
	ct := audioContentType(info)
	ext := audioExt(info)
	// 2) 时长：CallerProvided 优先；未指定走 probe 结果。
	if spec.Duration.Set {
		// 调用方已提供；保留。
	} else if info.State == audioprobe.DurationKnown {
		spec.Duration = Optional[time.Duration]{Value: time.Duration(info.Duration.Nanoseconds), Set: true}
	} else {
		// 未知时长且调用方未提供：拒绝整个调用，避免无声嵌入。
		return nil, &OperationError{
			Op: "Slide.AddAudio", Message: "audio duration unknown and not provided",
			Err: ErrDurationUnknown,
		}
	}

	// 3) 媒体 Part 规划（含 SHA-256 去重，content type 决定扩展）。
	sum := sha256.Sum256(data)
	mediaName, mediaOp, err := p.planAudioMedia(data, sum, ext, ct)
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	// 4) slide 关系：音频（p:nvPr/a:audioFile）与内置喇叭图标
	//    （p:blipFill/a:blip 必须指向图片，否则 PowerPoint 无法渲染图标）。
	relsOut, err := relsXML(p, s.part)
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	relsBase := relsOut
	curRels, ok, err := p.relsOf(s.part)
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	relType := opc.RelTypePrefix + "audio"
	rid := findInternalRelID(curRels, ok, relType, mediaName)
	if rid == "" {
		rid = nextRID(relsOut)
		relsOut = insertRel(relsOut, `<Relationship Id="`+rid+`" Type="`+relType+`" Target="../media/`+slideName(mediaName)+`"/>`)
	}
	// 4a) p14:media 媒体关系（Microsoft 2007 类型）——poster 图片 + 媒体的
	//     关联；缺它时 PowerPoint 拒绝含 poster 的 audio p:pic。
	mediaRid := findInternalRelID(curRels, ok, relMedia2007, mediaName)
	if mediaRid == "" {
		mediaRid = nextRID(relsOut)
		relsOut = insertRel(relsOut, `<Relationship Id="`+mediaRid+`" Type="`+relMedia2007+`" Target="../media/`+slideName(mediaName)+`"/>`)
	}
	// 4b) 内置图标作为图片 Part 嵌入（走 IMAGE-01 同源去重/命名）。
	iconName, iconOp, err := p.planMedia(audioSpeakerIconPNG, audioSpeakerIconKind)
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	iconRid := findInternalRelID(curRels, ok, relImage, iconName)
	if iconRid == "" {
		iconRid = nextRID(relsOut)
		relsOut = insertRel(relsOut, `<Relationship Id="`+iconRid+`" Type="`+relImage+`" Target="../media/`+slideName(iconName)+`"/>`)
	}
	// 5) 插入 p:pic 形式的音频形状。
	doc, tree, err := s.slideTree()
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	id, err := s.p.allocShapeID()
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	name := "Audio " + strconv.FormatInt(id, 10)
	sw, sh := p.slideSize()
	ox, oy, cx, cy := audioGeometry(spec, sw, sh)
	frag := buildAudioPicFragment(id, name, rid, mediaRid, iconRid, ext, ox, oy, cx, cy)
	ap, err := xmlstore.AppendChild(tree, []byte(frag))
	if err != nil {
		return nil, Annotate(mapXMLError(err), "Slide.AddAudio")
	}
	out, err := xmlstore.ApplyPatches(doc.Original(), []xmlstore.SpanPatch{ap})
	if err != nil {
		return nil, Annotate(mapXMLError(err), "Slide.AddAudio")
	}
	ops := make([]editplan.Operation, 0, 4)
	if mediaOp != nil {
		ops = append(ops, *mediaOp)
	}
	if iconOp != nil {
		ops = append(ops, *iconOp)
	}
	if !bytes.Equal(relsOut, relsBase) {
		ops = append(ops, relsPlanOp(p, s.part, relsOut))
	}
	ops = append(ops, editplan.Patch(s.part, out))
	if err := applyMultiPartPlan(p, editplan.NewMultiPartPlan(ops...)); err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}

	// 6) 落 AudioProfile 元数据（私有 Part + custom.xml 引用）。
	ap0 := AudioProfile{
		TrackKey:      spec.TrackKey,
		Role:          spec.Role,
		MediaPart:     mediaName,
		SlidePart:     s.part,
		ShapeID:       ShapeID(id),
		Duration:      spec.Duration.Value,
		Trigger:       PlaybackOnSlideEnter,
		ContentSHA256: hex.EncodeToString(sum[:]),
		Version:       1,
	}
	if err := p.recordAudioProfile(ap0); err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	// 7) 返回句柄：定位 spTree 末尾 p:pic（再次解析已提交字节）。
	as, err := s.lastAudioHandle()
	if err != nil {
		return nil, Annotate(err, "Slide.AddAudio")
	}
	return as, nil
}

// lastAudioHandle 在 spTree 末尾定位刚追加的 audio p:pic 元素。
//
// AddAudio 通过 fragment AppendChild + 单事务提交，doc 缓存会在 commit
// 时失效；这里重新 docOf 拿最新文档，按 z-order 末尾 p:pic 句柄化。
func (s *Slide) lastAudioHandle() (*AudioShape, error) {
	p := s.p
	doc, err := p.docOf(s.part)
	if err != nil {
		return nil, err
	}
	ids := doc.Elements(nsPresentationML, "spTree")
	if len(ids) == 0 {
		return nil, &OperationError{
			Op: "audio", Part: string(s.part),
			Message: "no spTree", Err: ErrMalformedPackage,
		}
	}
	tree := doc.Node(ids[0])
	for i := len(tree.Children) - 1; i >= 0; i-- {
		c := doc.Node(tree.Children[i])
		if c == nil || c.Namespace != nsPresentationML {
			continue
		}
		if c.Local() != "pic" {
			continue
		}
		// 收集 cNvPr id 与 name，构造 handlePath。
		cn := doc.Node(c.Children[0]) // nvPicPr
		if cn == nil {
			continue
		}
		// nvPicPr > cNvPr 子元素（前 0）。
		cnvpr := childOfKind(doc, cn, nsPresentationML, "cNvPr", 0)
		if cnvpr == nil {
			continue
		}
		idv, _ := cnvpr.Attr("", "id")
		namev, _ := cnvpr.Attr("", "name")
		_ = idv
		_ = namev
		return &AudioShape{
			shapeNode: shapeNode{p: p, part: s.part, path: recordPath(doc, c.ID), idHint: shapeNodeIDFromIDStr(idv)},
			role:      findRoleForAudio(c, doc),
			profile:   lastProfileByMedia(p),
		}, nil
	}
	return nil, Annotate(ErrNotFound, "audio handle not found")
}

// findRoleForAudio 是当前简化版本：默认叙事（未解析）。
func findRoleForAudio(_ *xmlstore.NodeRecord, _ *xmlstore.XMLDocument) AudioRole {
	return AudioRoleNarration
}

// lastProfileByMedia 返回最近一次 recordAudioProfile 提交的 Profile
// （即 /docProps/audio.xml 的最后一个 Profile 节点）。
//
// 实现上**必须复用 parseAudioProfile**，不要另写精简解析：历史上这里是
// 一份手写副本，只读了 trackKey/role/media/sha256/shapeID/version，漏掉
// slide/durMs/stMs/trigger —— 于是 AudioShape.Profile() 返回的 Duration
// 恒为 0（StartDelay/Trigger/SlidePart 同样丢失），而 PlanTimingSync 走
// 完整解析器却有值，两条路径语义不一致。详见 ADR-025 §后续。
func lastProfileByMedia(p *Presentation) AudioProfile {
	const partName opc.PartName = "/docProps/audio.xml"
	b, err := p.partBytes(partName)
	if err != nil {
		return AudioProfile{}
	}
	doc, err := xmlstore.Index(b)
	if err != nil {
		return AudioProfile{}
	}
	root := doc.Root()
	if root == nil || len(root.Children) == 0 {
		return AudioProfile{}
	}
	n := doc.Node(root.Children[len(root.Children)-1])
	if n == nil {
		return AudioProfile{}
	}
	ap, _ := parseAudioProfile(n)
	return ap
}

// ---------- 媒体 Part / 关系 Helper ----------

// audioContentType 由探测结果映射标准 Content Type。
func audioContentType(info audioprobe.MediaInfo) string {
	switch info.Container {
	case "wav":
		return "audio/wav"
	case "mp3":
		return "audio/mpeg"
	}
	return "application/octet-stream"
}

// audioExt 给出媒体 Part 扩展名（与 imageTypeEqual 一类处理）。
func audioExt(info audioprobe.MediaInfo) string {
	switch info.Container {
	case "wav":
		return "wav"
	case "mp3":
		return "mp3"
	}
	return "bin"
}

// hintFromName 从给定的 Part 名得出容器提示（仅后缀）。
func hintFromName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return ""
}

// slideMediaName 暂存时为媒体 Part 生成会话稳定的占位名（用于 hintFromName）。
func slideMediaName(key string) string {
	return "/ppt/media/" + key + ".tmp"
}

func (p *Presentation) planAudioMedia(data []byte, sum [32]byte, ext, ct string) (opc.PartName, *editplan.Operation, error) {
	for _, name := range p.pk.PartNames() {
		s := string(name)
		if !strings.HasPrefix(s, "/ppt/media/") {
			continue
		}
		if !strings.HasSuffix(s, "."+ext) {
			continue
		}
		c, ok := p.pk.ContentType(name)
		if !ok || c != ct {
			continue
		}
		b, err := p.partBytes(name)
		if err != nil {
			continue
		}
		if sha256.Sum256(b) == sum {
			return name, nil, nil
		}
	}
	for _, name := range p.sortedAddedPartNames() {
		ap0 := p.addedParts[name]
		s := string(name)
		if !strings.HasPrefix(s, "/ppt/media/") {
			continue
		}
		if !strings.HasSuffix(s, "."+ext) {
			continue
		}
		if ap0.ContentType != ct {
			continue
		}
		b, err := p.partBytes(name)
		if err != nil {
			continue
		}
		if sha256.Sum256(b) == sum {
			return name, nil, nil
		}
	}
	base := "/ppt/media/audio"
	n := 1
	for {
		candidate := opc.PartName(base + strconv.Itoa(n) + "." + ext)
		if !p.pk.HasPart(candidate) && p.addedParts[candidate].Content == nil {
			op := editplan.Add(candidate, data, ct)
			return candidate, &op, nil
		}
		n++
	}
}

// ---------- p:pic 形音频片段 ----------

// slideSize 返回 presentation.xml 中 p:sldSz 的尺寸（EMU）。缺失/非法时
// 回退到 16:9 标准尺寸（12192000×6858000）。
func (p *Presentation) slideSize() (int64, int64) {
	const defW, defH = 12192000, 6858000
	doc, err := p.presentationDoc()
	if err != nil {
		return defW, defH
	}
	for _, id := range doc.Elements(nsPresentationML, "sldSz") {
		n := doc.Node(id)
		if n == nil {
			continue
		}
		cxStr, okX := n.Attr("", "cx")
		cyStr, okY := n.Attr("", "cy")
		if !okX || !okY {
			continue
		}
		cx, errX := strconv.ParseInt(cxStr, 10, 64)
		cy, errY := strconv.ParseInt(cyStr, 10, 64)
		if errX == nil && errY == nil && cx > 0 && cy > 0 {
			return cx, cy
		}
	}
	return defW, defH
}

// audioGeometry 计算音频形状的几何框（EMU）。
//
// AudioSpec.X/Y/Width/Height 全零时采用默认值 914400×914400 EMU
// （1in×1in）并放置在**页面右下角**（距右/下边各留 0.25in 边距）——与
// PowerPoint 插入音频的角落位置一致，避免产生不可见的 0×0 形状或遮挡
// 正文内容。部分零值时按"缺失维度用默认"补齐：仅给尺寸时定位到右下角，
// 仅给位置时补默认尺寸。
func audioGeometry(spec AudioSpec, slideW, slideH int64) (ox, oy, cx, cy int64) {
	const defaultSize, margin = 914400, 228600
	cx = spec.Width
	cy = spec.Height
	if cx == 0 {
		cx = defaultSize
	}
	if cy == 0 {
		cy = defaultSize
	}
	ox = spec.X
	oy = spec.Y
	if ox == 0 && oy == 0 {
		ox = slideW - margin - cx
		oy = slideH - margin - cy
		if ox < 0 {
			ox = 0
		}
		if oy < 0 {
			oy = 0
		}
	}
	return ox, oy, cx, cy
}

// buildAudioPicFragment 返回 PowerPoint/WPS 均接受的 audio 形状片段。
//
// 结构合规性（ADR-025 / ADR-027 续）：
//   - `p:nvPicPr` 必须含 `p:nvPr`（CT_PictureNonVisual 三项 minOccurs=1），
//     音频引用 `<a:audioFile r:link>` 属于 **nvPr** 而非 blipFill；
//   - `p:blipFill/a:blip@r:embed` 必须指向 **图片（poster 图标）**，
//     由它渲染可见的喇叭按钮——指向音频文件时图标不可见；
//   - `p:nvPr` 必须带 `p:extLst/p:ext/p14:media@r:embed`（Microsoft 2007
//     media 关系）——poster 图片与媒体文件的关联，缺它时 PowerPoint
//     拒绝打开含 poster 的 audio p:pic；
//   - `p:cNvPr` 带 `<a:hlinkClick action="ppaction://media"/>`，使图标成为
//     可点击播放的媒体对象（PowerPoint 原生插入的等价形式）。
//
// 缺任一项时客户端表现异常：PowerPoint 判整包损坏（0x80070570）或图标
// 不可见/无声，而 WPS 宽容不报错。
func buildAudioPicFragment(id int64, name, audioRid, mediaRid, iconRid, ext string, ox, oy, cx, cy int64) string {
	_ = ext // 媒体类型由 Part 关系与 Content_Types 承载，片段内不再声明
	var sb strings.Builder
	sb.WriteString(`<p:pic>`)
	sb.WriteString(`<p:nvPicPr><p:cNvPr id="`)
	sb.WriteString(strconv.FormatInt(id, 10))
	sb.WriteString(`" name="`)
	xmlEscapeAttr(&sb, name)
	sb.WriteString(`"><a:hlinkClick r:id="" action="ppaction://media"/></p:cNvPr>`)
	sb.WriteString(`<p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr>`)
	sb.WriteString(`<p:nvPr><a:audioFile r:link="`)
	sb.WriteString(audioRid)
	sb.WriteString(`"/><p:extLst><p:ext uri="`)
	sb.WriteString(mediaExtURI)
	sb.WriteString(`"><p14:media xmlns:p14="`)
	sb.WriteString(nsPowerPoint2010)
	sb.WriteString(`" r:embed="`)
	sb.WriteString(mediaRid)
	sb.WriteString(`"/></p:ext></p:extLst></p:nvPr></p:nvPicPr>`)
	sb.WriteString(`<p:blipFill>`)
	sb.WriteString(`<a:blip r:embed="`)
	sb.WriteString(iconRid)
	sb.WriteString(`"/><a:stretch><a:fillRect/></a:stretch></p:blipFill>`)
	// 几何框由调用方经 AudioSpec.X/Y/Width/Height 提供；全零时由 AddAudio
	// 填入默认值（1in×1in @ 1in,1in），避免不可见的 0×0 形状。
	sb.WriteString(`<p:spPr><a:xfrm><a:off x="`)
	sb.WriteString(strconv.FormatInt(ox, 10))
	sb.WriteString(`" y="`)
	sb.WriteString(strconv.FormatInt(oy, 10))
	sb.WriteString(`"/><a:ext cx="`)
	sb.WriteString(strconv.FormatInt(cx, 10))
	sb.WriteString(`" cy="`)
	sb.WriteString(strconv.FormatInt(cy, 10))
	sb.WriteString(`"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>`)
	sb.WriteString(`</p:pic>`)
	return sb.String()
}

// xmlEscapeAttr 写一个属性值（双重 escape 走 xmlstore 但本片段全文 escape）。
func xmlEscapeAttr(sb *strings.Builder, v string) {
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch c {
		case '"':
			sb.WriteString("&quot;")
		case '&':
			sb.WriteString("&amp;")
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		default:
			sb.WriteByte(c)
		}
	}
}

// ---------- AudioProfile 元数据 ----------

// AudioProfile 记录库创建的一次音频嵌入（方案 §21.4）。
type AudioProfile struct {
	TrackKey  string
	Role      AudioRole
	MediaPart PartName
	// SlidePart 是音轨所在 slide Part（PlanTimingSync 按页聚合用）。
	SlidePart PartName
	ShapeID   ShapeID
	// Duration 是音轨时长（CallerProvided 或 probe 推导；0 = 未知）。
	Duration time.Duration
	// StartDelay 是播放起始偏移（SetPlayback 写入）。
	StartDelay time.Duration
	// Trigger 是触发方式（SetPlayback 写入；默认 OnSlideEnter）。
	Trigger       PlaybackTrigger
	ContentSHA256 string
	Version       int
}

// profileXMLAttrs 输出 Profile 元素的全部属性（读写两侧共享同一名集）。
func profileXMLAttrs(prof AudioProfile) string {
	return fmt.Sprintf(
		`trackKey=%q role=%q media=%q slide=%q shapeID=%q durMs=%q stMs=%q trigger=%q sha256=%q version=%q`,
		prof.TrackKey, prof.Role.String(), string(prof.MediaPart), string(prof.SlidePart),
		strconv.FormatInt(int64(prof.ShapeID), 10),
		strconv.FormatInt(prof.Duration.Milliseconds(), 10),
		strconv.FormatInt(prof.StartDelay.Milliseconds(), 10),
		prof.Trigger.String(),
		prof.ContentSHA256, strconv.Itoa(prof.Version),
	)
}

// parseAudioProfile 从 Profile 元素节点解析 AudioProfile。
func parseAudioProfile(n *xmlstore.NodeRecord) (AudioProfile, bool) {
	tk, ok := n.Attr("", "trackKey")
	if !ok || tk == "" {
		return AudioProfile{}, false
	}
	ap := AudioProfile{TrackKey: tk}
	if v, _ := n.Attr("", "role"); v != "" {
		ap.Role = roleFromString(v)
	}
	if v, _ := n.Attr("", "media"); v != "" {
		ap.MediaPart = opc.PartName(v)
	}
	if v, _ := n.Attr("", "slide"); v != "" {
		ap.SlidePart = opc.PartName(v)
	}
	if v, _ := n.Attr("", "shapeID"); v != "" {
		if sid, err := strconv.ParseInt(v, 10, 64); err == nil {
			ap.ShapeID = ShapeID(sid)
		}
	}
	if v, _ := n.Attr("", "durMs"); v != "" {
		if ms, err := strconv.ParseInt(v, 10, 64); err == nil {
			ap.Duration = time.Duration(ms) * time.Millisecond
		}
	}
	if v, _ := n.Attr("", "stMs"); v != "" {
		if ms, err := strconv.ParseInt(v, 10, 64); err == nil {
			ap.StartDelay = time.Duration(ms) * time.Millisecond
		}
	}
	switch v, _ := n.Attr("", "trigger"); v {
	case "onClick":
		ap.Trigger = PlaybackOnClick
	default:
		ap.Trigger = PlaybackOnSlideEnter
	}
	ap.ContentSHA256, _ = n.Attr("", "sha256")
	if v, _ := n.Attr("", "version"); v != "" {
		if ver, err := strconv.Atoi(v); err == nil {
			ap.Version = ver
		}
	}
	return ap, true
}

// recordAudioProfile 把 Profile 落 `/docProps/audio.xml` 自有命名空间扩展。
//
// 设计要点：每次重写整 Part（读 → 修改 → 全量写入）。多 Profile 累积
// 通过扫描现有 Profile 元素后追加新元素实现。Part 首次创建时插入骨架
// 单 Profile；后续每次通过 MultiPartPlan 把完整内容提交。
func (p *Presentation) recordAudioProfile(prof AudioProfile) error {
	const partName opc.PartName = "/docProps/audio.xml"
	xmlns := `https://schemas.example.org/F31/go-pptx/audio/2026`
	existing, err := p.partBytes(partName)
	if err != nil {
		// Part 不存在 → 直接 add 全量内容。
		buf := bytes.NewBuffer(nil)
		fmt.Fprintf(buf,
			`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
				`<AudioProfiles xmlns=%q>`+
				`<Profile %s/>`+
				`</AudioProfiles>`,
			xmlns, profileXMLAttrs(prof),
		)
		plan := editplan.NewMultiPartPlan(editplan.Add(partName, buf.Bytes(), "application/xml"))
		if err := applyMultiPartPlan(p, plan); err != nil {
			return Annotate(err, "recordAudioProfile")
		}
		return nil
	}
	// 既有 → 在 </AudioProfiles> 前插入新 Profile，再 patch 整 Part。
	closeTag := []byte("</AudioProfiles>")
	idx := bytes.Index(existing, closeTag)
	if idx < 0 {
		// 既有内容损坏：重置为仅含本条目。
		buf := bytes.NewBuffer(nil)
		fmt.Fprintf(buf,
			`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
				`<AudioProfiles xmlns=%q>`+
				`<Profile %s/>`+
				`</AudioProfiles>`,
			xmlns, profileXMLAttrs(prof),
		)
		if err := applySinglePartPatch(p, partName, buf.Bytes()); err != nil {
			return Annotate(err, "recordAudioProfile")
		}
		return nil
	}
	ins := append([]byte(nil), existing[:idx]...)
	ins = append(ins, []byte("<Profile "+profileXMLAttrs(prof)+"/>")...)
	ins = append(ins, existing[idx:]...)
	if err := applySinglePartPatch(p, partName, ins); err != nil {
		return Annotate(err, "recordAudioProfile")
	}
	return nil
}

// updateAudioProfile 按 TrackKey 修改 Profile（mutate 就地改写后全量重写
// 该 Part）。不存在返回 ErrNotFound。
func (p *Presentation) updateAudioProfile(trackKey string, mutate func(*AudioProfile)) error {
	const partName opc.PartName = "/docProps/audio.xml"
	b, err := p.partBytes(partName)
	if err != nil {
		return Annotate(err, "updateAudioProfile")
	}
	doc, err := xmlstore.Index(b)
	if err != nil {
		return Annotate(err, "updateAudioProfile")
	}
	root := doc.Root()
	found := false
	out := bytes.NewBuffer(nil)
	out.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<AudioProfiles xmlns="https://schemas.example.org/F31/go-pptx/audio/2026">`)
	for _, id := range root.Children {
		n := doc.Node(id)
		if n == nil {
			continue
		}
		prof, ok := parseAudioProfile(n)
		if !ok {
			continue
		}
		if prof.TrackKey == trackKey {
			mutate(&prof)
			found = true
		}
		out.WriteString("<Profile " + profileXMLAttrs(prof) + "/>")
	}
	out.WriteString(`</AudioProfiles>`)
	if !found {
		return Annotate(ErrNotFound, "updateAudioProfile")
	}
	if err := applySinglePartPatch(p, partName, out.Bytes()); err != nil {
		return Annotate(err, "updateAudioProfile")
	}
	return nil
}

// audioProfilesOfSlide 返回挂在指定 slide Part 上的全部 Profile。
func (p *Presentation) audioProfilesOfSlide(slide opc.PartName) []AudioProfile {
	const partName opc.PartName = "/docProps/audio.xml"
	b, err := p.partBytes(partName)
	if err != nil {
		return nil
	}
	doc, err := xmlstore.Index(b)
	if err != nil {
		return nil
	}
	root := doc.Root()
	var out []AudioProfile
	for _, id := range root.Children {
		n := doc.Node(id)
		if n == nil {
			continue
		}
		if prof, ok := parseAudioProfile(n); ok && prof.SlidePart == slide {
			out = append(out, prof)
		}
	}
	return out
}

// findAudioProfile 按 TrackKey 查已有 Profile。
func (p *Presentation) findAudioProfile(trackKey string) *AudioProfile {
	const partName opc.PartName = "/docProps/audio.xml"
	b, err := p.partBytes(partName)
	if err != nil {
		return nil
	}
	doc, err := xmlstore.Index(b)
	if err != nil {
		return nil
	}
	root := doc.Root()
	for _, id := range root.Children {
		n := doc.Node(id)
		if n == nil {
			continue
		}
		if prof, ok := parseAudioProfile(n); ok && prof.TrackKey == trackKey {
			cp := prof
			return &cp
		}
	}
	return nil
}

func roleFromString(s string) AudioRole {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "narration":
		return AudioRoleNarration
	case "background":
		return AudioRoleBackground
	case "effect":
		return AudioRoleEffect
	}
	return AudioRoleNarration
}

// ---------- 错误映射 ----------

// DebugAudioXML 返回音频元数据 Part 当前字节（供测试诊断）。
func (p *Presentation) DebugAudioXML() string {
	if p == nil || p.closed {
		return ""
	}
	const partName opc.PartName = "/docProps/audio.xml"
	if b, err := p.partBytes(partName); err == nil {
		return string(b)
	}
	return ""
}

// mapProbeError 把 a audioprobe.ProbeError / ErrMalformedMedia 映射到根包错误码。
func mapProbeError(err error) error {
	if err == nil {
		return nil
	}
	var pe *audioprobe.ProbeError
	if errors.As(err, &pe) {
		switch {
		case errors.Is(pe.Err, audioprobe.ErrMalformedMedia):
			return &OperationError{Op: "audio probe", Message: pe.Message, Err: ErrUnsupportedFormat}
		}
	}
	return err
}

// sourceRef 是 AudioShape.AudioSource 的返回值占位（运行时创建）。
// 真实实现由 AUDIO-02/03 接入，本文件保证接口存在。
type sourceRef struct {
	// 字节（已暂存）+ 媒体名 + contentType。
	part opc.PartName
	ct   string
	p    *Presentation
}

// Open 返回字节流的拷贝读端（Reader 关闭后不影响源）。
// 为简便起见包级使用 io.NopCloser/bytes.NewReader。
func (s sourceRef) Open(ctx context.Context) (io.ReadCloser, error) {
	if s.p == nil || s.p.closed {
		return nil, Annotate(ErrClosed, "audio source")
	}
	b, err := s.p.partBytes(s.part)
	if err != nil {
		return nil, Annotate(err, "audio source")
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

// DeclaredType 返回 Content Type。
func (s sourceRef) DeclaredType() string { return s.ct }
