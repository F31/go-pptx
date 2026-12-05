// 公共 capability manifest 与六维能力报告（CAP-01，M7 第一项）。
//
// 设计来源：方案 §12.2（操作级能力报告）+ §23.2（`pptx capability` CLI）
// + §2.4 护城河第 2 项（带 schemaVersion 的机器可读 capability manifest）。
//
// 能力协商协议：用 Inspect / Create / Edit / Preserve / Render / Play
// 六维状态替代单一 FullySupported 标签；状态枚举为 Supported、Partial、
// Unsupported、Untested，每维附 Note / AppliesTo / Limits 字段。维度状态
// 必须与对应领域 API 实现的范围一致（如 Preserve 与 SaveReport、改写后
// 字节级保留保证声明同源；Render 整体推迟到原生渲染立项；Play 受限于
// AUDIO-01/02/03 与 timing 保留）。
//
// schemaVersion 独立于 SDK 版本管理。当前版本 "go-pptx.capability/1.0"
// 是 M7/CAP-01 引入；后续调整按 v1.x 递增并在 ADR 记录；不兼容变更升
// 大版本。
package pptx

import (
	"encoding/json"
	"os"
	"sort"
	"time"
)

// CapabilityManifestSchemaVersion 是 capability manifest 当前 schema
// 版本。任何对该 JSON 结构的不兼容变更都需在此处升大版本号。
const CapabilityManifestSchemaVersion = "go-pptx.capability/1.0"

// CapabilityManifestDimensionKey 是 CapabilityManifest.Dimensions 的键集。
// 顺序与维度枚举保持一致（Inspect / Create / Edit / Preserve / Render / Play）。
const (
	CapabilityInspect  = "inspect"
	CapabilityCreate   = "create"
	CapabilityEdit     = "edit"
	CapabilityPreserve = "preserve"
	CapabilityRender   = "render"
	CapabilityPlay     = "play"
)

// CapabilityStatus 是六维能力条目的状态枚举。
//
// Stable: iota 枚举值（Supported / Partial / Unsupported / Untested）及其
// String() 返回值在 v1.0 后锁死——capability manifest 作为机器可读 JSON
// 的状态字段，下游解析器依赖此枚举字符串。仅允许追加新枚举值。
type CapabilityStatus int

const (
	// StatusUntested 表示尚未在真实语料上验证（默认且对调用方透明）。
	StatusUntested CapabilityStatus = iota
	// StatusUnsupported 表示已声明不支持，调用方应降级或绕开。
	StatusUnsupported
	// StatusPartial 表示在受限子集已验证支持，未覆盖路径会显式报错。
	StatusPartial
	// StatusSupported 表示该维度下核心场景已在金样与测试中验证。
	StatusSupported
)

// String 返回状态的字符串形态（用于 JSON 序列化与日志）。
func (s CapabilityStatus) String() string {
	switch s {
	case StatusUntested:
		return "Untested"
	case StatusUnsupported:
		return "Unsupported"
	case StatusPartial:
		return "Partial"
	case StatusSupported:
		return "Supported"
	}
	return "Unknown"
}

// MarshalJSON 把 CapabilityStatus 序列化为字符串。
func (s CapabilityStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// UnmarshalJSON 把 CapabilityStatus 从字符串反序列化。
func (s *CapabilityStatus) UnmarshalJSON(b []byte) error {
	var raw string
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	switch raw {
	case "Untested":
		*s = StatusUntested
	case "Unsupported":
		*s = StatusUnsupported
	case "Partial":
		*s = StatusPartial
	case "Supported":
		*s = StatusSupported
	default:
		*s = StatusUntested
	}
	return nil
}

// CapabilityDimension 是六维能力中一维的状态条目（CAP-01）。
//
// Status 维度判定；Notes 是给人/调用方看的简短结论；AppliesTo 列出
// 该状态所依附的客户端/版本/子集（如 "PowerPoint 2019+"、
// "p:transition 仅 fade"）；Limits 列出已知限制（"5 分钟以内"、
// "未识别过渡返回 ErrUnsupportedEdit" 等）。字段全部允许空字符串/空
// 切片；序列化时 nil 切片写为 []。
//
// Stable: 字段集与 json 标签在 v1.0 后锁死——capability manifest 作为
// 机器可读 JSON 的事实标准，外部消费方按 json tag 反序列化。仅允许追加
// 新字段（保持向后兼容），不允许重命名/移除/修改 json 标签。
type CapabilityDimension struct {
	Status    CapabilityStatus `json:"status"`
	Notes     string           `json:"notes,omitempty"`
	AppliesTo []string         `json:"appliesTo,omitempty"`
	Limits    []string         `json:"limits,omitempty"`
}

// CapabilityFeature 是 2.3 矩阵中一行特性的能力快照。维度外的精细化报告；
// 对应 §24 各工作包与完成标准。
//
// Key 是稳定的反向域名式标识（capability 维度内唯一；不跨 SDK 版本复用）。
// Stage 是当前里程碑（M0–M8）。TargetTier 是设计态目标档位（P/R/E/F，详
// 见 §2.3）。
//
// Stable: 字段集与 json 标签在 v1.0 后锁死——CapabilityFeature 是 capability
// manifest 中按 Key 字典序稳定排列的事实单元，外部消费方按 json tag 反
// 序列化。仅允许追加新字段（保持向后兼容），不允许重命名/移除已有字段
// 或修改 json 标签。
type CapabilityFeature struct {
	Key         string           `json:"key"`
	Name        string           `json:"name"`
	Stage       string           `json:"stage,omitempty"`
	TargetTier  string           `json:"targetTier,omitempty"`
	Status      CapabilityStatus `json:"status"`
	WorkPackage string           `json:"workPackage,omitempty"`
	Notes       string           `json:"notes,omitempty"`
	Limits      []string         `json:"limits,omitempty"`
	AppliesTo   []string         `json:"appliesTo,omitempty"`
}

// CapabilityManifestSource 描述 manifest 来源（输入文件元数据）。
// Size 为未压缩字节数；Input 路径可空（构造时未指定时省略）。
//
// Stable: 字段集与 json 标签在 v1.0 后锁死——Source 作为 manifest 的来源
// 描述（输入文件路径 + 字节数），外部消费方按 json tag 反序列化。仅允许
// 追加新字段（保持向后兼容），不允许重命名/移除已有字段或修改 json 标签。
type CapabilityManifestSource struct {
	Input string `json:"input,omitempty"`
	Size  int64  `json:"size,omitempty"`
}

// CapabilityManifest 是单次能力报告的完整可序列化形态（CAP-01）。
//
// 输出采用扁平结构以兼容主流 JSON 序列化器；Dimensions 用键索引而非
// 数组，保持维度顺序稳定。Source 与 SDKVersion 均可为空字符串（未设
// 链接器变量 / 未提供输入文件）。
//
// Stable: 顶层 JSON 结构（含 SchemaVersion / SDKVersion / GeneratedAt /
// Source / Dimensions / Features / Diagnostics）在 v1.0 后锁死。Capabilities
// schemaVersion 不兼容变更升大版本（详见 CapabilityManifestSchemaVersion）。
// 仅允许追加新顶层字段；不允许重命名/移除已有字段或修改 json 标签。
type CapabilityManifest struct {
	SchemaVersion string                         `json:"schemaVersion"`
	SDKVersion    string                         `json:"sdkVersion,omitempty"`
	GeneratedAt   string                         `json:"generatedAt"`
	Source        CapabilityManifestSource       `json:"source"`
	Dimensions    map[string]CapabilityDimension `json:"dimensions"`
	Features      []CapabilityFeature            `json:"features,omitempty"`
	Diagnostics   []Diagnostic                   `json:"diagnostics,omitempty"`
}

// newCapabilityManifest 构造一个干净的 manifest 骨架（含 schemaVersion、
// GeneratedAt、Dimensions 初值）。
func newCapabilityManifest() CapabilityManifest {
	now := time.Now().UTC()
	return CapabilityManifest{
		SchemaVersion: CapabilityManifestSchemaVersion,
		SDKVersion:    SDKVersion,
		GeneratedAt:   now.Format(time.RFC3339),
		Source:        CapabilityManifestSource{},
		Dimensions: map[string]CapabilityDimension{
			CapabilityInspect:  {},
			CapabilityCreate:   {},
			CapabilityEdit:     {},
			CapabilityPreserve: {},
			CapabilityRender:   {},
			CapabilityPlay:     {},
		},
		Features: []CapabilityFeature{},
	}
}

// NewCapabilityManifest 是 newCapabilityManifest 的公共入口——wasm/check
// 等复用此 API 构建默认能力报告而无需打开 Presentation。
func NewCapabilityManifest() CapabilityManifest { return newCapabilityManifest() }

// PopulateCapabilityDimensions 填充六维状态。公共入口，便于 WASM/CLI
// 等所有需要展示能力维度的工具共享同一事实来源。
func PopulateCapabilityDimensions(m *CapabilityManifest) { populateCapabilityDimensions(m) }

// PopulateCapabilityFeatures 填充 2.3 矩阵的逐项状态。公共入口。
func PopulateCapabilityFeatures(m *CapabilityManifest) { populateCapabilityFeatures(m) }

// SortCapabilityFeatures 按 Key 字典序稳定排序 Feature 列表。公共入口。
func SortCapabilityFeatures(m *CapabilityManifest) {
	sort.SliceStable(m.Features, func(i, j int) bool {
		return m.Features[i].Key < m.Features[j].Key
	})
}

// SDKVersion 由链接器注入（-ldflags '-X github.com/F31/go-pptx/v2/pptx.SDKVersion=v0.x.y'）。
// 注意路径必须是**声明该变量的包**（v2 起为 .../v2/pptx）；路径写错不会报错，只会
// 静默注入失败并把版本留成 "dev"，发布前应用 `pptx -v` 复核。
// 留空时 Capability() 默认 "dev"；CI 发布构建要求注入且与 git tag 一致。
var SDKVersion = ""

// Capability 输出当前 SDK 编译期能力的 manifest（CAP-01）。不打开也不
// 修改输入文件；sourcePath 仅用于 Source 字段展示，可为空字符串。返回
// 的 manifest 与 SaveReport 共享事实来源（同套保真保证 / 同套支持范围）。
func (p *Presentation) Capability(sourcePath string) CapabilityManifest {
	m := newCapabilityManifest()
	if sourcePath != "" {
		if info, err := os.Stat(sourcePath); err == nil && !info.IsDir() {
			m.Source.Input = sourcePath
			m.Source.Size = info.Size()
		} else {
			// 文件不可访问时仍记录源路径以便诊断，但不计入 Size。
			m.Source.Input = sourcePath
		}
	}
	populateCapabilityDimensions(&m)
	populateCapabilityFeatures(&m)
	sort.SliceStable(m.Features, func(i, j int) bool {
		return m.Features[i].Key < m.Features[j].Key
	})
	return m
}

// populateCapabilityDimensions 填入六维状态。该函数与各功能工作包
// （TEXT-* / CHART-* / LAYOUT-* / STYLE-* / GEOM-* / AUDIO-* 等）一致：
// 任何新增 E/F 档能力都需在此更新对应维度。
func populateCapabilityDimensions(m *CapabilityManifest) {
	m.Dimensions[CapabilityInspect] = CapabilityDimension{
		Status: StatusSupported,
		Notes:  "全包结构 IR + 所有 R 档只读 API：Shape / Fill / Effects / Geometry / Layout / Style / AnimationTransition 等。",
		Limits: []string{
			"未识别元素降级为只读 + Diagnostic，不返 error。",
			"渲染相关断言（颜色像素级一致）不进入 Inspect；保留扩展点。",
		},
	}
	m.Dimensions[CapabilityCreate] = CapabilityDimension{
		Status: StatusPartial,
		Notes:  "受限创建：text / shape / picture / table / audio / video / chart / slide（显式 API，§20.2）。",
		AppliesTo: []string{
			"Slide.AddTextBox / AddAutoShape / AddPicture / AddPictureWithSVG / AddTable / AddAudio / AddVideo / AddChart",
			"Slide.SetBackground / LayoutRef.SetBackground / MasterRef.SetBackground",
			"Slide.AddSlideWithPlaceholders / AddSlide / NewBatch / Batch.Commit",
			"Slide.RemoveShape / MoveShape（z-order 调整）",
			"TextFrame.AddParagraph（段落创建；Run 已有 AddRun）",
			"Shape.SetFill / Shape.SetLine / PictureSpec.Crop / Theme().SetFonts/SetColors / MasterRef.AddLayout",
			"Presentation.AddSlide / Clone 同文档受限复制",
		},
		Limits: []string{
			"未声明的 shape 类型返回 ErrUnsupportedEdit。",
			"AutoShape.Geometry 需为合法 preset 名（a:prstGeom@prst）；不白名单，由调用方自担拼写。",
			"AddTextBox/AddAutoShape 仅创建顶层形状；组内子形状不暴露独立创建 API。",
			"Batch 首批覆盖 TextBox/AutoShape/Table；Picture/Chart 批量随媒体/图表批次扩展。",
			"RemoveShape 拒绝删除被 p:timing 引用（@spid）的形状；媒体共享 Part 保留（GC 推迟）。",
			"音频/视频需提供 source 字节或 MediaSource；不允许凭空构造。",
		},
	}
	m.Dimensions[CapabilityEdit] = CapabilityDimension{
		Status: StatusPartial,
		Notes:  "跨 Run 替换 + 属性 patch + 受限播放编辑（AddAudio/SetPlayback/SetAdvanceAfter）。",
		AppliesTo: []string{
			"Presentation.ReplaceText / ParseMarks 等批量变更",
			"Slide.UpsertNarration / ApplyTimingPlan / SetAdvanceAfter",
		},
		Limits: []string{
			"未覆盖的目标返回 ErrUnsupportedEdit（不解 lxml 全量改写）。",
			"未修改 Part 字节级保留；补丁保证由 SaveReport 声明。",
		},
	}
	m.Dimensions[CapabilityPreserve] = CapabilityDimension{
		Status: StatusSupported,
		Notes:  "SaveReport 列出 ChangedParts / Diagnostics；未修改 Part 字节级保留（SHA256 复测断言）。",
		AppliesTo: []string{
			"Presentation.Save / Presentation.Write",
		},
		Limits: []string{
			"未修改 Part 解压后字节哈希必须与源文件一致（§15.3 发布硬门槛）。",
			"未知内容按 §4.3 patches 策略保留，不静默丢弃。",
			"需要的 destructive 操作必须显式 opt-in（不接受全局 AllowLossy）。",
		},
	}
	m.Dimensions[CapabilityRender] = CapabilityDimension{
		Status: StatusUntested,
		Notes:  "Renderer 接口契约已落地于 render 子包（§23.1）；原生渲染实现不在核心里程碑（方案 §14），后续立项。",
		Limits: []string{
			"M1 不实现字体 shaping / 换行 / 复杂脚本 / SmartArt / 动画渲染。",
			"不得用于 V1 视觉一致宣称；任何预览能力须明确标注为有限预览。",
		},
	}
	m.Dimensions[CapabilityPlay] = CapabilityDimension{
		Status: StatusPartial,
		Notes:  "配音受限 E（AUDIO-01/02/03 已声明 AudioProfile）；timing 整体未实现求值，仅做结构保留。",
		AppliesTo: []string{
			"Slide.AddAudio / SetPlayback / UpsertNarration",
			"Slide.SetAdvanceAfter / ApplyTimingPlan",
		},
		Limits: []string{
			"原 p:timing 子树按 M0 起 P 档透传；解析与求值待立项。",
			"AdvanceAfter 仅在显式设置时写入；不推断音频时长。",
		},
	}
}

// populateCapabilityFeatures 填入 2.3 矩阵的逐项状态。每个条目对应
// §24 一行工作包 + §2.3 一行特性，避免矩阵与 backlog 失联。
func populateCapabilityFeatures(m *CapabilityManifest) {
	m.Features = append(m.Features, []CapabilityFeature{
		{
			Key: "core.opc_zip_index", Name: "OPC ZIP 索引与资源预算",
			Stage: "M0", TargetTier: "E", WorkPackage: "OPC-01",
			Status: StatusSupported, Notes: "路径 / 重复项 / 超限测试通过。",
		},
		{
			Key: "core.xml_namespace_aware", Name: "命名空间感知解析与原始跨度",
			Stage: "M0", TargetTier: "E", WorkPackage: "XML-01",
			Status: StatusSupported,
		},
		{
			Key: "core.xml_patch", Name: "文本/属性补丁与结构插入",
			Stage: "M0", TargetTier: "E", WorkPackage: "XML-02",
			Status: StatusSupported,
			Notes:  "未修改区域保留，补丁冲突可检测。",
		},
		{
			Key: "core.opc_relationships", Name: "关系图与 Content Types 主 Part 发现",
			Stage: "M1", TargetTier: "E", WorkPackage: "OPC-02",
			Status: StatusSupported,
		},
		{
			Key: "save.atomic", Name: "原子保存与失败恢复",
			Stage: "M1", TargetTier: "E", WorkPackage: "SAVE-02",
			Status: StatusSupported,
			Limits: []string{"拒绝原位保存（源文件实体需经外部备份后由调用方覆盖）。"},
		},
		{
			Key: "save.saver_report", Name: "SaveReport（修改/保留 Part 与诊断）",
			Stage: "M1", TargetTier: "E", WorkPackage: "SAVE-02",
			Status: StatusSupported,
		},
		{
			Key: "save.deterministic", Name: "确定性保存（固定 ZIP 时间与 docProps modified）",
			Stage: "M1", TargetTier: "E", WorkPackage: "DETER-01",
			Status: StatusSupported,
			Limits: []string{
				"未修改的非 XML Part 保留源压缩方法；跨来源打包一致需 D1b 压缩规范化。",
				"承诺边界为同一输入包字节 + 同一文档状态。",
			},
		},
		{
			Key: "model.presentation", Name: "Presentation / Slide / Shape 受控句柄",
			Stage: "M1", TargetTier: "E", WorkPackage: "MODEL-01",
			Status: StatusSupported,
		},
		{
			Key: "fill.write", Name: "形状填充写入",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "FILL-01",
			Status: StatusPartial,
			Notes:  "FillSpec：none/solid/linear/path gradient + alpha；pattern/effect 显式拒绝。",
			Limits: []string{"不支持 pattern fill、图片填充；外阴影见 effect.shadow。", "色标 2–N、位置递增；颜色支持 sRGB/scheme。"},
		},
		{
			Key: "effect.shadow", Name: "形状效果写入",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "EFFECT-01",
			Status: StatusPartial,
			Notes:  "SetShadow/SetGlow/SetSoftEdge/SetReflection/SetInnerShadow/SetFillOverlay/SetBlur 及 Clear*：a:effectLst 下七类效果，保留其它效果。key 保留 effect.shadow 兼容。",
			Limits: []string{"不支持 effectDag；图表/表格等无 p:spPr 返回 ErrUnsupportedEdit。", "PowerPoint 同 effectLst 的 shadow+glow 可能只保留 shadow。", "fillOverlay 颜色必须包 a:solidFill。", "a:blur@grow 重存后可能被丢弃。"},
		},
		{
			Key: "line.write", Name: "线条写入",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "LINE-02",
			Status: StatusPartial,
			Notes:  "LineSpec：width、fill、dash/customDash、cap/join、head/tail arrow。",
			Limits: []string{"不支持 compound line、未知 dash/arrow enum。", "零宽线最小可见宽度不自动修正。"},
		},
		{
			Key: "background", Name: "页面背景",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "BG-01",
			Status: StatusPartial,
			Notes:  "Slide/Layout/Master.SetBackground：solid/gradient/image + follow-master。",
			Limits: []string{"图片背景首版仅 stretch，不支持 tile。", "主题 bgRef 仅读，不写效果。"},
		},
		{
			Key: "image.crop", Name: "图片矩形裁剪与格式矩阵",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "IMAGE-02",
			Status: StatusPartial,
			Notes:  "PictureSpec.Crop 写 a:srcRect；PictureShape.SetCropGeometry 写 p:pic/a:custGeom；支持 PNG/JPEG/GIF/BMP/TIFF/EMF/WMF。",
			Limits: []string{"EMF/WMF/TIFF 只做头部尺寸探测，不保证所有客户端渲染。", "不支持 JPEG2000/JBIG2/CCITT/alpha mask。"},
		},
		{
			Key: "image.crop_geometry", Name: "图片自定义几何裁剪",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "GEOM-03",
			Status: StatusPartial,
			Notes:  "PictureShape.SetCropGeometry：p:pic/a:custGeom；空路径重置 rect。",
			Limits: []string{"不生成 alpha mask/图层蒙版。", "部分客户端对图片 custGeom 解释不同。"},
		},
		{
			Key: "image.alpha", Name: "图片透明度",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "GEOM-03",
			Status: StatusPartial,
			Notes:  "PictureShape.SetTransparency/Transparency：a:blip/a:alphaModFix。",
			Limits: []string{"不生成 alpha mask 几何/图层蒙版。", "alphaModFix 与主题效果可能叠加。"},
		},
		{
			Key: "image.svg", Name: "SVG + PNG fallback",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "IMAGE-02",
			Status: StatusPartial,
			Notes:  "AddPictureWithSVG：fallback 为主 blip，SVG 通过 asvg:svgBlip 扩展引用；只存储不执行。",
			Limits: []string{"SVG 扩展 URI 需客户端金样确认。", "拒绝 script/foreignObject/外部 href；上限 MaxSVGBytes。"},
		},
		{
			Key: "theme.write", Name: "主题字体与颜色写入",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "THEME-02",
			Status: StatusPartial,
			Notes:  "Theme().SetFonts 写 major/minor latin/ea/cs；SetColors 写 12 色。",
			Limits: []string{"不写 a:fmtScheme；不写 script 字体 fallback 列表。"},
		},
		{
			Key: "layout.create", Name: "版式创建与未使用清理",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "LAYOUT-02",
			Status: StatusPartial,
			Notes:  "MasterRef.AddLayout 创建带占位符/可选纯色背景的版式；RemoveUnusedLayouts 清理。",
			Limits: []string{"不创建新 master；LayoutSpec 首版只支持占位符与纯色/渐变背景。", "复杂母版样式编辑不在首版。"},
		},
		{
			Key: "batch.media", Name: "Batch Picture/Chart",
			Stage: "v2.3", TargetTier: "E", WorkPackage: "BULK-01",
			Status: StatusSupported,
			Notes:  "Batch.AddPicture/AddChart 与 TextBox/AutoShape/Table 共用一次事务提交。",
			Limits: []string{"图片/图表失败时整批丢弃，预分配 ID 不复用。"},
		},
		{
			Key: "link.write", Name: "形状/文本超链接",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "LINK-01",
			Status: StatusPartial,
			Notes:  "AutoShape/PictureShape/TextRun.SetLink：外部 URL + 内部页面跳转；Link 读回。",
			Limits: []string{"仅 http/https/mailto/tel；不支持 file/javascript/vbscript。", "不做动作按钮、点击动画与外部文件打开动作。"},
		},
		{
			Key: "group.write", Name: "形状组合与解散",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "GRP-01",
			Status: StatusPartial,
			Notes:  "AddGroup 按 ID 组合顶层形状并保持子坐标；GroupShape.Ungroup 原位还原。",
			Limits: []string{"不支持连接符/freeform 与嵌套组专用 API。", "组合后子形状旧句柄失效（预期）。"},
		},
		{
			Key: "connector.write", Name: "连接符写入",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "GRP-01",
			Status: StatusPartial,
			Notes:  "AddConnector：line/straightConnector1/bentConnectorN/curvedConnectorN；复用 LineSpec；支持 stCxn/endCxn、AutoRoute 与 rect/roundRect/ellipse 站点锚定（UseSites）。",
			Limits: []string{"UseSites 仅覆盖 rect/roundRect/ellipse；未知 preset/越界站点回退边界。", "自动避障未实现：PowerPoint 16 拒收 custGeom 连接符。", "不做 freeform 手势编辑。"},
		},
		{
			Key: "ole.embed", Name: "OLE 对象嵌入",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "OLE-01",
			Status: StatusPartial,
			Notes:  "AddOLEObject：p:graphicFrame + p:oleObj + preview pic；Data 或 LinkTarget 二选一；ShowAsIcon/LinkManualUpdate。",
			Limits: []string{"不创建/解析 OLE 负载；只做嵌入/链接与引用。", "不做图标文件自定义或激活动作。"},
		},
		{
			Key: "geometry.freeform", Name: "页面坐标 freeform",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "GEOM-03",
			Status: StatusPartial,
			Notes:  "AddFreeform：页面 EMU 点序列自动包围盒/平移，写 moveTo/lnTo/close。",
			Limits: []string{"只写直线段；曲线/圆弧用 AddCustomShape。", "零宽高退化输入拒绝。"},
		},
		{
			Key: "geometry.custom", Name: "自定义几何写入",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "GEOM-03",
			Status: StatusPartial,
			Notes:  "AddCustomShape：a:custGeom pathLst（moveTo/lnTo/arcTo/cubicBezTo/quadBezTo/close）+ gdLst guides。",
			Limits: []string{"不做公式求值/约束求解/布尔运算。", "路径/命令/guide 数受 MaxCustomPaths/MaxCustomPathCommands/MaxCustomGuides 限制。"},
		},
		{
			Key: "slide.placeholders", Name: "标准版式与占位符克隆",
			Stage: "v2.2", TargetTier: "E", WorkPackage: "SLIDE-02",
			Status: StatusSupported,
			Notes:  "New() 内置 Blank / Title Slide / Title and Content / Two Content；AddSlideWithPlaceholders 克隆可编辑占位符并跳过 latent。",
			Limits: []string{"AddSlide 默认仍为空页；克隆是显式入口。", "仅克隆 p:sp 占位符；图片/图表占位符不在首版。", "非标准前缀的用户模板可能因命名空间作用域拒绝克隆。"},
		},
		{
			Key: "slide.size", Name: "幻灯片尺寸读取与创建期设置",
			Stage: "v2.2", TargetTier: "E", WorkPackage: "SLIDE-01",
			Status: StatusSupported,
			Notes:  "SlideSize() 读取 p:sldSz；New(WithSlideSize) 写入 custom/标准类型。",
			Limits: []string{"已有页面后不支持改尺寸（ErrUnsupportedEdit）。", "范围 1–56 英寸（914400–51206400 EMU）。"},
		},
		{
			Key: "bulk.shape", Name: "单事务批量形状构建与样式",
			Stage: "v2.2", TargetTier: "E", WorkPackage: "BULK-01",
			Status: StatusPartial,
			Notes:  "Slide.NewBatch / Batch.AddTextBox / AddAutoShape / AddTable / Commit；Slide.SetShapesFill / SetShapesLine 批量样式；一次 revision、失败零残留。",
			Limits: []string{"已有形状批量样式仅覆盖 Fill/Line。", "错误为 sticky；任一目标失败后整批丢弃。"},
		},
		{
			Key: "text.authoring", Name: "创建侧文本框与段落格式",
			Stage: "v2.2", TargetTier: "E", WorkPackage: "TEXT-04a",
			Status: StatusPartial,
			Notes:  "TextBoxSpec.Body 支持 insets/anchor/wrap/autofit；ParagraphSpec 支持对齐/缩进/行距/段前段后/bullet 与多 Run。",
			Limits: []string{"不支持 buBlip/未知 bullet；图案填充与效果写入不在本批。"},
		},
		{
			Key: "text.paragraphs_runs", Name: "段落 / Run / 备注属性 patch",
			Stage: "M2", TargetTier: "E", WorkPackage: "TEXT-01",
			Status: StatusSupported,
		},
		{
			Key: "text.cross_run_replace", Name: "跨 Run 替换与整批变更",
			Stage: "M2", TargetTier: "E", WorkPackage: "TEXT-02",
			Status: StatusSupported,
			Limits: []string{"Unicode / 超链接 / 字段边界用例通过。"},
		},
		{
			Key: "text.bodyprops_advanced", Name: "文本框高级项（numCol / vert / anchorCtr）",
			Stage: "M6", TargetTier: "R+E", WorkPackage: "TEXT-03",
			Status: StatusPartial,
			Notes:  "R 档全集解析；E 档子集 white-list（horz/vert/vert270/wordArtVert/eaVert/mongolianVert）。",
		},
		{
			Key: "text.fields_slidenum_datetime", Name: "字段全集（slidenum / datetime）",
			Stage: "M6", TargetTier: "R", WorkPackage: "TEXT-03",
			Status: StatusPartial,
			Limits: []string{"其它字段类型返回 ErrUnsupportedEdit。"},
		},
		{
			Key: "media.picture", Name: "图片添加 / 替换 / 共享引用",
			Stage: "M2", TargetTier: "E", WorkPackage: "IMAGE-01",
			Status: StatusSupported,
		},
		{
			Key: "media.audio_narration", Name: "配音嵌入（AudioProfile / AddAudio）",
			Stage: "M4", TargetTier: "E", WorkPackage: "AUDIO-01",
			Status: StatusSupported,
		},
		{
			Key: "media.audio_playback", Name: "播放树增量编辑与翻页",
			Stage: "M4", TargetTier: "E", WorkPackage: "AUDIO-02",
			Status: StatusSupported,
		},
		{
			Key: "media.audio_timing_plan", Name: "幂等配音与计时计划",
			Stage: "M4", TargetTier: "E", WorkPackage: "AUDIO-03",
			Status: StatusSupported,
		},
		{
			Key: "media.video_shape", Name: "视频媒体形状",
			Stage: "M6", TargetTier: "E", WorkPackage: "VIDEO-01",
			Status: StatusPartial,
			Limits: []string{"MP4 + WebM；WAV/AVI 等返回 ErrUnsupportedFormat。"},
		},
		{
			Key: "geom.basic_units", Name: "几何单位 / 组矩阵 / 四角边界",
			Stage: "M3", TargetTier: "E", WorkPackage: "GEOM-01",
			Status: StatusSupported,
		},
		{
			Key: "unit.rounding", Name: "EMU 取整契约（Pt 输入 + RoundToEven）",
			Stage: "M3", TargetTier: "E", WorkPackage: "UNIT-01",
			Status: StatusPartial,
			Limits: []string{
				"首批覆盖 TextBox/AutoShape/Picture 的 Pt 重载；Table/Chart/Video/Audio 待真实消费者出现。",
				"既有 EMUFromPoints/Inches 保持 legacy math.Round，不与新契约混用。",
			},
		},
		{
			Key: "geom.full_readonly", Name: "几何全集 / 自定义路径 / 效果 / 渐变 / 图案 / 线条",
			Stage: "M6", TargetTier: "R", WorkPackage: "GEOM-02",
			Status: StatusSupported,
			Notes:  "R 档全集解析（prstGeom adjusts + custGeom guides/paths + effectLst/scene3d/sp3d + fill/blip/pat/grad + ln）。",
		},
		{
			Key: "style.basic", Name: "基础占位符与样式解析",
			Stage: "M2", TargetTier: "E", WorkPackage: "STYLE-01",
			Status: StatusSupported,
		},
		{
			Key: "style.matrix_and_color", Name: "主题样式矩阵 + 颜色变换全集",
			Stage: "M6", TargetTier: "R", WorkPackage: "STYLE-02",
			Status: StatusSupported,
			Notes:  "28 种变换（hue/sat/lum/red/green/blue/gamma/invGamma 已纳入）+ RefFont + ThemeColor 解析；未修改 E 子集待立项。",
		},
		{
			Key: "layout.section_fonts_handout_kinsoku", Name: "章节 / 嵌入字体 / 讲义母版 / 避头尾",
			Stage: "M6", TargetTier: "R", WorkPackage: "LAYOUT-01",
			Status: StatusSupported,
		},
		{
			Key: "animation.transition", Name: "过渡动画 R 档 + 基础 E",
			Stage: "M6", TargetTier: "R", WorkPackage: "ANIM-02",
			Status: StatusPartial,
			Limits: []string{"p14:morph 解析；E 档 fade / push / wipe 等基础。"},
		},
		{
			Key: "animation.timing_preserved", Name: "p:timing 全子树保留",
			Stage: "M0", TargetTier: "P", WorkPackage: "OPC-02",
			Status: StatusSupported,
			Notes:  "M0 起 P 档透传；求值与编辑待立项。",
		},
		{
			Key: "chart.three_types", Name: "受限三类图表（柱 / 折 / 饼）",
			Stage: "M5", TargetTier: "E", WorkPackage: "CHART-01",
			Status: StatusSupported,
		},
		{
			Key: "chart.labels_trendline_error_axis", Name: "图表标签 / 趋势线 / 误差线 / 轴扩展",
			Stage: "M6", TargetTier: "R", WorkPackage: "CHART-02",
			Status: StatusSupported,
			Notes:  "图表级与主系列/常见 overlay 级 c:dLbls；位置按类型白名单；系列 spPr 支持纯色填充/线条；line/scatter/bubble 支持 marker；轴支持主/次网格线与数字格式。",
		},
		{
			Key: "chart.combo", Name: "图表组合与双轴",
			Stage: "v2.4", TargetTier: "E", WorkPackage: "CHART-03",
			Status: StatusPartial,
			Notes:  "bar+line、bar+area、bar+line+area、line+line、bar+bar、area+line；支持次坐标轴。",
			Limits: []string{"scatter+line、area+bar 等其它组合未实现。", "组合图共享图表级数据标签/图例配置。"},
		},
		{
			Key: "table.basic_richtext", Name: "富文本表格与合并样式子集",
			Stage: "M3", TargetTier: "E", WorkPackage: "TABLE-01",
			Status: StatusPartial,
			Limits: []string{"基础合并 / 单元格边距与对齐；样式全表待立项。"},
		},
		{
			Key: "table.exact_write", Name: "表格结构化写入与共享边归属",
			Stage: "M3", TargetTier: "E", WorkPackage: "TABLE-02",
			Status: StatusPartial,
			Notes:  "四向/双对角线边框（solid/dash）、纯色填充、创建期合并、边距/锚点、tableStyleId；既有单元格支持显式样式读写；AssignGridBorders 按边界唯一归属。",
			Limits: []string{
				"表格样式矩阵不解析；只引用内置/自定义 styleId。",
				"合并区的共享边由 GridBorders.ApplyToCells 取外边界；内部边不写。",
			},
		},
		{
			Key: "clone.within_document", Name: "同文档受限页面复制",
			Stage: "M5", TargetTier: "E", WorkPackage: "CLONE-01",
			Status: StatusSupported,
		},
		{
			Key: "clone.cross_document", Name: "跨文档受限页面复制",
			Stage: "M8", TargetTier: "E", WorkPackage: "CLONE-02",
			Status: StatusPartial,
			Notes:  "源页全部内容复制为追加到目标文档 sldIdLst 末尾的新页面，返回新句柄；媒体总是独立复制（跨包无法共享字节）。",
			Limits: []string{
				"版式/母版按内容字节完全一致匹配复用；目标不存在匹配版式则整体拒绝（ErrUnsupportedEdit），不克隆版式/母版链，避免产出残缺目标页。",
				"源页关系流出现 OLE/SmartArt 等未知内部关系类型、notesSlide 回引非源页、嵌入工作簿携带自身关系流等结构异常时整体拒绝，零残留。",
				"未提供版式/母版级别的跨文档深度克隆（仅复用，不复制版式树）；该子集等待后续工作包立项。",
			},
		},
		{
			Key: "tool.cli_ir", Name: "CLI 与 IR 导出",
			Stage: "M5+M6", TargetTier: "E", WorkPackage: "TOOL-01",
			Status: StatusSupported,
			Notes:  "inspect / validate / replace / narrate / timing-plan / export-ir 全部可用；schemaVersion 与 SDK 解耦。",
		},
		{
			Key: "tool.capability_manifest", Name: "capability manifest 与 schema",
			Stage: "M7", TargetTier: "R+E", WorkPackage: "CAP-01",
			Status: StatusSupported,
			Notes:  "六维状态与 SaveReport/能力报告一致；schemaVersion=go-pptx.capability/1.0。",
		},
		{
			Key: "tool.wasm_inspect", Name: "WASM 编译目标与浏览器端只读检查工具",
			Stage: "M7", TargetTier: "E", WorkPackage: "TOOL-02",
			Status: StatusPartial,
			Notes:  "wasm/check 单元测试 + Node 烟雾测试覆盖；真实浏览器矩阵为持续验证项。",
			Limits: []string{
				"仅只读检查（Inspect/Capability/Validate/SchemaVersion），不含编辑。",
				"文件不经网络上传，全部在本设备解析。",
			},
		},
		{
			Key: "animation.timing_ir", Name: "动画时序只读 IR",
			Stage: "M7", TargetTier: "R", WorkPackage: "TIMIR-01",
			Status: StatusSupported,
			Notes:  "基于 internal/xmlstore.Scanner 构建节点索引树；自闭合 cond + 空 childTnLst 边缘 case 已修复；估计值不得作为 AdvanceAfter 计算输入。",
			Limits: []string{
				"未识别的动画子元素输出为 OpaqueNode 并计入诊断，不猜测语义。",
			},
		},
		{
			Key: "template.binding", Name: "模板数据绑定引擎",
			Stage: "M7", TargetTier: "E", WorkPackage: "TPL-01",
			Status: StatusPartial,
			Notes:  "ADR 013：构建在保真补丁与跨 Run 替换之上；plan 纯读校验 + 单事务提交。",
			Limits: []string{
				"仅绑定幻灯片形状/表格/图表，不覆盖备注页与母版/版式文本。",
				"行循环内不支持嵌套条件段落；标记须独占段落且 #each/#/each 同行配对。",
				"图表绑定需以 pptx.ChartData 类型值按形状名匹配（JSON/CLI 无法表达）。",
			},
		},
		{
			Key: "diff.semantic_audit", Name: "语义 diff 与审计",
			Stage: "M8", TargetTier: "R", WorkPackage: "DIFF-01",
			Status: StatusPartial,
			Notes:  "已落地（ir.Diff + pptx diff CLI）；构建在 IR 投影与 TIMIR-01 时序摘要之上。",
			Limits: []string{
				"页面对齐按 SlideID/形状 ID 相似度启发式，复杂重排可能报为删页+加页",
				"未识别结构差异聚合为 opaque 摘要，不深入元素级",
				"图表/媒体仅比较存在性与文件级摘要，不比较内部数据点",
			},
		},
		{
			Key: "rendering.native", Name: "原生渲染（Renderer 接口 + 高质量缩略图）",
			Stage: "M7+", TargetTier: "F", WorkPackage: "RENDER-01(接口) / (future)(实现)",
			Status: StatusUntested,
			Notes:  "Renderer 接口契约已定义于 render 子包（§23.1：Renderer/RenderOptions/RenderCapabilities/RenderedSlide/RenderAll）；原生实现（高质量缩略图，ADR 014）仍后续立项，不进入核心里程碑。",
		},
	}...)
}

// MarshalManifest 把 manifest 序列化为稳定顺序的 JSON 字节流。
// 不可序列化的字段（如 time.Time）以 RFC3339 字符串形式固定。
func MarshalManifest(m CapabilityManifest) ([]byte, error) {
	return json.Marshal(m)
}

// UnmarshalManifest 从字节流还原 manifest。出错时返回原解析错误；
// SchemaVersion 与 CapabilityManifestSchemaVersion 不一致默认仍接受
// （调用方按需校验；保留兼容入口）。
func UnmarshalManifest(b []byte) (CapabilityManifest, error) {
	var m CapabilityManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return CapabilityManifest{}, err
	}
	return m, nil
}

// MarshalManifestIndent 同 MarshalManifest 但使用 indent 缩进（CLI
// 默认输出格式，供人阅读；机器消费请走 MarshalManifest）。
func MarshalManifestIndent(m CapabilityManifest, indent string) ([]byte, error) {
	return json.MarshalIndent(m, "", indent)
}
