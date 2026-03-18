package models

// CheckResult 表示单项合规检测结果
type CheckResult struct {
	Name       string `json:"name"`       // 检测项名称
	Component  string `json:"component"`  // 所属组件: base, keystone, glance, nova, neutron, cinder, horizon, swift
	Category   string `json:"category"`   // 分类: hardware, repo, ntp, security, network, service, api, config
	Pass       bool   `json:"pass"`       // 是否通过
	Message    string `json:"message"`    // 结果摘要
	Current    string `json:"current"`    // 当前实际值
	Expected   string `json:"expected"`   // 期望达标值
	Suggestion string `json:"suggestion"` // 修复建议（仅失败时有值）
}

// InitResult 表示单项初始化部署结果
type InitResult struct {
	Name    string // 步骤名称
	Success bool   // 是否成功
	Message string // 结果描述
	Detail  string // 详细输出
}

// ScoreResult 表示总体评分结果
type ScoreResult struct {
	TotalScore      float64                   // 最终总分
	MaxScore        float64                   // 满分
	CategoryScores  map[string]CategoryScore  // 按分类的分项成绩
	ComponentScores map[string]ComponentScore // 按组件的分项成绩
	IsFatal         bool                      // 是否触发致命项一票否决
	FatalReason     string                    // 致命原因
	CheckedModule   string                    // 本次检测的模块名 (base/keystone/all等)
}

// CategoryScore 表示某一分类的得分详情
type CategoryScore struct {
	Name     string        // 分类名称
	Score    float64       // 实际得分
	MaxScore float64       // 该分类满分
	Items    []CheckResult // 该分类下的所有检测项
}

// ComponentScore 表示某一 OpenStack 组件的得分
type ComponentScore struct {
	Name     string        // 组件中文名称
	Score    float64       // 实际得分
	MaxScore float64       // 该组件满分
	Pass     bool          // 组件是否整体通过
	Items    []CheckResult // 该组件下的所有检测项
}

// OpenStack 组件常量定义
const (
	CompBase      = "base"
	CompKeystone  = "keystone"
	CompGlance    = "glance"
	CompPlacement = "placement"
	CompNova      = "nova"
	CompNeutron   = "neutron"
	CompCinder    = "cinder"
	CompHorizon   = "horizon"
	CompSwift     = "swift"
)

// AllComponents 所有支持的组件（按安装顺序）
var AllComponents = []string{
	CompBase,
	CompKeystone,
	CompGlance,
	CompPlacement,
	CompNova,
	CompNeutron,
	CompCinder,
	CompHorizon,
	CompSwift,
}

// ComponentNameMap 组件中文名称映射
var ComponentNameMap = map[string]string{
	CompBase:      "基础环境",
	CompKeystone:  "Keystone 认证服务",
	CompGlance:    "Glance 镜像服务",
	CompPlacement: "Placement 资源追踪",
	CompNova:      "Nova 计算服务",
	CompNeutron:   "Neutron 网络服务",
	CompCinder:    "Cinder 块存储",
	CompHorizon:   "Horizon 控制面板",
	CompSwift:     "Swift 对象存储",
}
