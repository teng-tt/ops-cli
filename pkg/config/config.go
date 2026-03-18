package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 系统全局配置结构体
type Config struct {
	Global    GlobalConfig    `yaml:"global"`
	Init      InitConfig      `yaml:"init"`
	Check     CheckConfig     `yaml:"check"`
	OpenStack OpenStackConfig `yaml:"openstack"`
	Score     ScoreConfig     `yaml:"score"`
	Report    ReportConfig    `yaml:"report"`
}

// GlobalConfig 全局参数
type GlobalConfig struct {
	LogPath  string `yaml:"log_path"`
	LogLevel string `yaml:"log_level"`
}

// InitConfig 初始化部署参数
type InitConfig struct {
	Hostname string         `yaml:"hostname"`
	Hosts    []HostEntry    `yaml:"hosts"`
	Network  NetworkConfig  `yaml:"network"`
	Yum      YumConfig      `yaml:"yum"`
	Chrony   ChronyConfig   `yaml:"chrony"`
	Security SecurityConfig `yaml:"security"`
	Kernel   KernelConfig   `yaml:"kernel"`
}

// HostEntry 主机解析条目
type HostEntry struct {
	IP   string `yaml:"ip"`
	Name string `yaml:"name"`
}

// NetworkConfig 网络配置
type NetworkConfig struct {
	IP      string `yaml:"ip"`
	Netmask string `yaml:"netmask"`
	Gateway string `yaml:"gateway"`
	DNS     string `yaml:"dns"`
}

// YumConfig 软件源配置
type YumConfig struct {
	Backup bool        `yaml:"backup"`
	Repos  []RepoEntry `yaml:"repos"`
}

// RepoEntry 仓库源条目
type RepoEntry struct {
	Name     string `yaml:"name"`
	BaseURL  string `yaml:"baseurl"`
	Enabled  bool   `yaml:"enabled"`
	GPGCheck bool   `yaml:"gpgcheck"`
}

// ChronyConfig 时间同步配置
type ChronyConfig struct {
	NTPServers  []string `yaml:"ntp_servers"`
	AllowSubnet string   `yaml:"allow_subnet"`
}

// SecurityConfig 安全基线配置
type SecurityConfig struct {
	DisableFirewall bool `yaml:"disable_firewall"`
	DisableSELinux  bool `yaml:"disable_selinux"`
}

// KernelConfig 内核参数配置
type KernelConfig struct {
	Sysctl map[string]string `yaml:"sysctl"`
	Limits []LimitEntry      `yaml:"limits"`
}

// LimitEntry 系统资源限制条目
type LimitEntry struct {
	Domain string `yaml:"domain"`
	Type   string `yaml:"type"`
	Item   string `yaml:"item"`
	Value  string `yaml:"value"`
}

// CheckConfig 合规检测参数
type CheckConfig struct {
	Hardware HardwareCheck `yaml:"hardware"`
	RepoURLs []string      `yaml:"repo_urls"`
	NTP      NTPCheck      `yaml:"ntp"`
	Network  NetworkCheck  `yaml:"network"`
}

// HardwareCheck 硬件资源阈值
type HardwareCheck struct {
	MinCPU      int `yaml:"min_cpu"`
	MinMemoryGB int `yaml:"min_memory_gb"`
	MinDiskGB   int `yaml:"min_disk_gb"`
}

// NTPCheck NTP检测阈值
type NTPCheck struct {
	MaxOffsetMs float64 `yaml:"max_offset_ms"`
}

// NetworkCheck 网络检测目标
type NetworkCheck struct {
	DNSTargets  []string     `yaml:"dns_targets"`
	PingTargets []PingTarget `yaml:"ping_targets"`
}

// PingTarget Ping检测目标
type PingTarget struct {
	Gateway string `yaml:"gateway"`
}

// OpenStackConfig OpenStack 组件检测配置
type OpenStackConfig struct {
	ControllerIP string           `yaml:"controller_ip"`
	AuthURL      string           `yaml:"auth_url"`
	AdminUser    string           `yaml:"admin_user"`
	AdminPass    string           `yaml:"admin_pass"`
	AdminProject string           `yaml:"admin_project"`
	Region       string           `yaml:"region"`
	Components   ComponentsConfig `yaml:"components"`
}

// ComponentsConfig 各 OpenStack 组件配置
type ComponentsConfig struct {
	Keystone  KeystoneConfig  `yaml:"keystone"`
	Glance    GlanceConfig    `yaml:"glance"`
	Placement PlacementConfig `yaml:"placement"`
	Nova      NovaConfig      `yaml:"nova"`
	Neutron   NeutronConfig   `yaml:"neutron"`
	Cinder    CinderConfig    `yaml:"cinder"`
	Horizon   HorizonConfig   `yaml:"horizon"`
	Swift     SwiftConfig     `yaml:"swift"`
}

// KeystoneConfig Keystone 认证服务检测参数
type KeystoneConfig struct {
	Enabled        bool     `yaml:"enabled"`
	Port           int      `yaml:"port"`
	DBName         string   `yaml:"db_name"`
	ExpectServices []string `yaml:"expect_services"`
}

// GlanceConfig Glance 镜像服务检测参数
type GlanceConfig struct {
	Enabled  bool   `yaml:"enabled"`
	APIPort  int    `yaml:"api_port"`
	DBName   string `yaml:"db_name"`
	ImageDir string `yaml:"image_dir"`
}

// PlacementConfig Placement 资源追踪检测参数
type PlacementConfig struct {
	Enabled bool   `yaml:"enabled"`
	Port    int    `yaml:"port"`
	DBName  string `yaml:"db_name"`
}

// NovaConfig Nova 计算服务检测参数
type NovaConfig struct {
	Enabled      bool     `yaml:"enabled"`
	APIPort      int      `yaml:"api_port"`
	VNCPort      int      `yaml:"vnc_port"`
	DBName       string   `yaml:"db_name"`
	ComputeNodes []string `yaml:"compute_nodes"`
}

// NeutronConfig Neutron 网络服务检测参数
type NeutronConfig struct {
	Enabled     bool   `yaml:"enabled"`
	APIPort     int    `yaml:"api_port"`
	DBName      string `yaml:"db_name"`
	NetworkType string `yaml:"network_type"`
}

// CinderConfig Cinder 块存储检测参数
type CinderConfig struct {
	Enabled bool   `yaml:"enabled"`
	APIPort int    `yaml:"api_port"`
	DBName  string `yaml:"db_name"`
}

// HorizonConfig Horizon 控制面板检测参数
type HorizonConfig struct {
	Enabled bool `yaml:"enabled"`
	Port    int  `yaml:"port"`
}

// SwiftConfig Swift 对象存储检测参数
type SwiftConfig struct {
	Enabled   bool `yaml:"enabled"`
	ProxyPort int  `yaml:"proxy_port"`
}

// ScoreConfig 评分权重配置
type ScoreConfig struct {
	Weights          map[string]int `yaml:"weights"`
	ComponentWeights map[string]int `yaml:"component_weights"`
	FatalItems       []string       `yaml:"fatal_items"`
}

// ReportConfig 报表参数
type ReportConfig struct {
	StudentName string `yaml:"student_name"`
	StudentID   string `yaml:"student_id"`
	CourseName  string `yaml:"course_name"`
	DeviceInfo  string `yaml:"device_info"`
	OutputDir   string `yaml:"output_dir"`
}

// Load 从文件路径加载并解析 YAML 配置
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	cfg.applyDefaults()

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("配置校验失败: %w", err)
	}

	return cfg, nil
}

// applyDefaults 填充缺省值
func (c *Config) applyDefaults() {
	if c.Global.LogPath == "" {
		c.Global.LogPath = "/var/log/ops-cli.log"
	}
	if c.Global.LogLevel == "" {
		c.Global.LogLevel = "INFO"
	}
	if c.Report.OutputDir == "" {
		c.Report.OutputDir = "./"
	}
	if c.Report.CourseName == "" {
		c.Report.CourseName = "云计算基础架构平台搭建（OpenStack）"
	}
	if c.Check.NTP.MaxOffsetMs == 0 {
		c.Check.NTP.MaxOffsetMs = 1.0
	}
	if c.Check.Hardware.MinCPU == 0 {
		c.Check.Hardware.MinCPU = 2
	}
	if c.Check.Hardware.MinMemoryGB == 0 {
		c.Check.Hardware.MinMemoryGB = 8
	}
	if c.Check.Hardware.MinDiskGB == 0 {
		c.Check.Hardware.MinDiskGB = 50
	}
	if c.Score.Weights == nil {
		c.Score.Weights = map[string]int{
			"network":  20,
			"ntp":      30,
			"security": 20,
			"hardware": 15,
			"repo":     15,
		}
	}
	if c.Score.ComponentWeights == nil {
		c.Score.ComponentWeights = map[string]int{
			"base":      15,
			"keystone":  15,
			"glance":    10,
			"placement": 5,
			"nova":      20,
			"neutron":   15,
			"cinder":    10,
			"horizon":   5,
			"swift":     5,
		}
	}
	// OpenStack 组件默认端口
	if c.OpenStack.AuthURL == "" {
		c.OpenStack.AuthURL = "http://controller:5000/v3"
	}
	if c.OpenStack.AdminUser == "" {
		c.OpenStack.AdminUser = "admin"
	}
	if c.OpenStack.AdminProject == "" {
		c.OpenStack.AdminProject = "admin"
	}
	if c.OpenStack.Region == "" {
		c.OpenStack.Region = "RegionOne"
	}
	oc := &c.OpenStack.Components
	if oc.Keystone.Port == 0 {
		oc.Keystone.Port = 5000
	}
	if oc.Keystone.DBName == "" {
		oc.Keystone.DBName = "keystone"
	}
	if oc.Glance.APIPort == 0 {
		oc.Glance.APIPort = 9292
	}
	if oc.Glance.DBName == "" {
		oc.Glance.DBName = "glance"
	}
	if oc.Glance.ImageDir == "" {
		oc.Glance.ImageDir = "/var/lib/glance/images"
	}
	if oc.Placement.Port == 0 {
		oc.Placement.Port = 8778
	}
	if oc.Placement.DBName == "" {
		oc.Placement.DBName = "placement"
	}
	if oc.Nova.APIPort == 0 {
		oc.Nova.APIPort = 8774
	}
	if oc.Nova.VNCPort == 0 {
		oc.Nova.VNCPort = 6080
	}
	if oc.Nova.DBName == "" {
		oc.Nova.DBName = "nova"
	}
	if oc.Neutron.APIPort == 0 {
		oc.Neutron.APIPort = 9696
	}
	if oc.Neutron.DBName == "" {
		oc.Neutron.DBName = "neutron"
	}
	if oc.Neutron.NetworkType == "" {
		oc.Neutron.NetworkType = "linuxbridge"
	}
	if oc.Cinder.APIPort == 0 {
		oc.Cinder.APIPort = 8776
	}
	if oc.Cinder.DBName == "" {
		oc.Cinder.DBName = "cinder"
	}
	if oc.Horizon.Port == 0 {
		oc.Horizon.Port = 80
	}
	if oc.Swift.ProxyPort == 0 {
		oc.Swift.ProxyPort = 8080
	}
}

// validate 校验必填项
func (c *Config) validate() error {
	if c.Init.Hostname == "" {
		return fmt.Errorf("init.hostname 不能为空")
	}
	if len(c.Init.Chrony.NTPServers) == 0 {
		return fmt.Errorf("init.chrony.ntp_servers 不能为空")
	}
	return nil
}
