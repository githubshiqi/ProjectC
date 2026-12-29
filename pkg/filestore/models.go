// Package filestore provides JSON file-based database storage.
// Each "database" is a single JSON file containing an array of records.
package filestore

// ──────────────────────────────────────────────
// Database 1: Brand
// ──────────────────────────────────────────────

type Brand struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`             // 英文名
	NameCN           string   `json:"nameCN"`           // 中文名
	Mission          string   `json:"mission"`
	Vision           string   `json:"vision"`
	Slogan           string   `json:"slogan"`
	LogoConcept      string   `json:"logoConcept"`      // Logo 设计理念
	Logo             string   `json:"logo"`
	Tone             string   `json:"tone"`
	Values           []string `json:"values"`           // 品牌价值观
	ForbiddenPhrases []string `json:"forbiddenPhrases"`
	Keywords         []string `json:"keywords"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
}

// ── Brand sub-tables ─────────────────────────

// BrandTone — 品牌语调（独立可编辑单条记录）
type BrandTone struct {
	ID        string `json:"id"`
	BrandID   string `json:"brandId"`
	Content   string `json:"content"` // 语调描述
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// BrandValue — 品牌价值观（每条一个价值观）
type BrandValue struct {
	ID        string `json:"id"`
	BrandID   string `json:"brandId"`
	Value     string `json:"value"` // 价值观内容
	SortOrder int    `json:"sortOrder"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// BrandKeyword — 品牌关键词
type BrandKeyword struct {
	ID        string `json:"id"`
	BrandID   string `json:"brandId"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// BrandForbidden — 禁用话术
type BrandForbidden struct {
	ID        string `json:"id"`
	BrandID   string `json:"brandId"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Database 2: Products
// ──────────────────────────────────────────────

type ProductStatus string

const (
	StatusDesigning  ProductStatus = "设计中"
	StatusPrototyping ProductStatus = "打样"
	StatusProduction ProductStatus = "量产"
	StatusDiscontinued ProductStatus = "停产"
)

type Product struct {
	ID             string        `json:"id"`
	Category       string        `json:"category"`       // 产品线分类
	CategoryEN     string        `json:"categoryEN"`     // 英文分类名
	Name           string        `json:"name"`
	Variant        string        `json:"variant"`        // 型号/变体(如"圆锥形"/"扁平型")
	Usage          string        `json:"usage"`          // 用途/适用场景
	TargetUsers    []string      `json:"targetUsers"`    // 目标用户群体
	Specifications string        `json:"specifications"` // 规格说明
	Supplier       string        `json:"supplier"`
	Cost           float64       `json:"cost"`           // 成本(元)
	Status         ProductStatus `json:"status"`
	CreatedAt      string        `json:"createdAt"`
	UpdatedAt      string        `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Database 3: Persona
// ──────────────────────────────────────────────

type Persona struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Age       int      `json:"age"`
	Traits    []string `json:"traits"`    // 特征标签
	Problems  []string `json:"problems"`  // 口腔问题
	Scenarios []string `json:"scenarios"` // 使用场景
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Database 4: Pain (痛点 — 关联产品/视频/实验)
// ──────────────────────────────────────────────

type Pain struct {
	ID           string `json:"id"`
	Description  string `json:"description"`  // 痛点描述
	Why          string `json:"why"`          // 为什么会这样
	ProductID    string `json:"productId"`    // 关联产品 ID
	ProductName  string `json:"productName"`  // 关联产品名称(冗余方便阅读)
	VideoID      string `json:"videoId"`      // 关联视频编号
	ExperimentID string `json:"experimentId"` // 关联实验编号
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Database 5: Evidence (科学证据 — 全部引用来源)
// ──────────────────────────────────────────────

type SourceType string

const (
	SourceTextbook   SourceType = "教材"
	SourcePaper      SourceType = "论文"
	SourceClinical   SourceType = "临床研究"
	SourceGuideline  SourceType = "指南"
	SourceAI         SourceType = "AI"
)

type Evidence struct {
	ID          string     `json:"id"`
	Topic       string     `json:"topic"`       // 主题(如"牙菌斑")
	Description string     `json:"description"` // 内容简述
	Source      string     `json:"source"`      // 来源出处
	SourceType  SourceType `json:"sourceType"`  // 来源类型
	SourceURL   string     `json:"sourceUrl"`   // 来源链接
	KeyFinding  string     `json:"keyFinding"`  // 核心结论(一句话)
	CreatedAt   string     `json:"createdAt"`
	UpdatedAt   string     `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Database 6: Content (内容 — 可变为视频/图文/直播/公众号)
// ──────────────────────────────────────────────

type ContentType string

const (
	ContentKnowledge  ContentType = "知识"
	ContentTutorial   ContentType = "教程"
	ContentQA         ContentType = "问答"
	ContentStory      ContentType = "故事"
)

type ContentFormat string

const (
	FormatVideo      ContentFormat = "视频"
	FormatImageText  ContentFormat = "图文"
	FormatLive       ContentFormat = "直播"
	FormatArticle    ContentFormat = "公众号"
)

type Content struct {
	ID          string          `json:"id"`
	Type        ContentType     `json:"type"`
	Topic       string          `json:"topic"`
	Outline     string          `json:"outline"`     // 内容大纲
	Formats     []ContentFormat `json:"formats"`     // 可转换的形式
	PainID      string          `json:"painId"`      // 关联痛点
	EvidenceID  string          `json:"evidenceId"`  // 关联证据
	ProductID   string          `json:"productId"`   // 关联产品
	Status      string          `json:"status"`      // 状态：选题/创作中/已完成/已发布
	CreatedAt   string          `json:"createdAt"`
	UpdatedAt   string          `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Database 7: Assets (素材库 — 统一管理)
// ──────────────────────────────────────────────

type AssetType string

const (
	AssetVideo  AssetType = "视频"
	AssetImage  AssetType = "图片"
	AssetSVG    AssetType = "SVG"
	AssetAI     AssetType = "AI文件"
	AssetAudio  AssetType = "音频"
	Asset3D     AssetType = "3D模型"
	AssetDoc    AssetType = "文档"
)

type Asset struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        AssetType `json:"type"`
	Format      string    `json:"format"`      // 文件格式 (mp4, png, svg, ai, mp3, etc.)
	FilePath    string    `json:"filePath"`    // 存储路径
	Description string    `json:"description"`
	Tags        []string  `json:"tags"`        // 标签方便检索
	ProductID   string    `json:"productId"`   // 关联产品
	CreatedAt   string    `json:"createdAt"`
	UpdatedAt   string    `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Database 8: Tasks (CEO 任务管理)
// ──────────────────────────────────────────────

type TaskStatus string

const (
	TaskTodo    TaskStatus = "Todo"
	TaskDoing   TaskStatus = "Doing"
	TaskDone    TaskStatus = "Done"
	TaskBlocked TaskStatus = "Blocked"
)

type Task struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	ProductID   string     `json:"productId"`   // 关联产品
	ProductName string     `json:"productName"` // 冗余
	Assignee    string     `json:"assignee"`
	Deadline    string     `json:"deadline"`    // "2026-07-20"
	Status      TaskStatus `json:"status"`
	Notes       string     `json:"notes"`       // 备注
	CreatedAt   string     `json:"createdAt"`
	UpdatedAt   string     `json:"updatedAt"`
}

// ──────────────────────────────────────────────
// Metadata wrapper (each JSON file is one Table)
// ──────────────────────────────────────────────

type Table[T any] struct {
	Name    string `json:"name"`
	Records []T    `json:"records"`
}