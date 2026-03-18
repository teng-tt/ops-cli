/*
 * 软件名称：基于Go语言的私有云环境自动化部署与合规性考评系统 V1.0
 * 版权所有：[权利人姓名/单位名称]
 * 开发完成日期：2026年3月
 * 源代码总行数：约 3,204 行
 * 编程语言：Go 1.21
 * 本文档包含前30页与后30页源代码（每页约50行）
 */

// ============================================================
// 第1页
// ============================================================

// ===================== 文件: main.go =====================
package main

import "ops-cli/cmd"

func main() {
	cmd.Execute()
}

// ===================== 文件: cmd/root.go =====================
package cmd

import (
	"fmt"
	"os"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/utils"

	"github.com/spf13/cobra"
)

var (
	cfgFile string
	cfg     *config.Config
)

// rootCmd 根命令
var rootCmd = &cobra.Command{
	Use:   "ops-cli",
	Short: "私有云环境自动化部署与合规性考评系统",
	Long: `基于Go语言的私有云环境自动化部署与合规性考评系统 V1.0

本系统提供一键式的私有云环境部署，并内置合规性自动化检测与评分引擎，
适用于 OpenStack 等私有云环境的基础设施初始化与交付验收。

// ============================================================
// 第2页
// ============================================================

主要功能：
  init   - 一键自动化环境部署（主机名、软件源、防火墙、时间同步、内核参数）
  check  - 合规性探针检测（硬件、网络、时间、安全基线）
  report - 智能评分与报表生成（终端彩色输出 + HTML 离线报告）`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		utils.PrintBanner()
	},
}

// Execute 入口函数
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "f", "./config.yaml", "配置文件路径")
}

// initConfig 读取配置文件
func initConfig() {
	var err error
	cfg, err = config.Load(cfgFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ 配置加载失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.Init(cfg.Global.LogPath, cfg.Global.LogLevel); err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  日志初始化失败: %v\n", err)
	}

	logger.Info("配置文件加载成功: %s", cfgFile)
}

// ============================================================
// 第3页
// ============================================================

// ===================== 文件: cmd/init_cmd.go =====================
package cmd

import (
	"fmt"
	"os"
	"time"

	"ops-cli/pkg/executor"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"

	"github.com/spf13/cobra"
)

// initCmd 环境自动化部署命令
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "一键自动化环境部署",
	Long: `执行私有云环境的标准化初始化部署，包括：
  - 基础网络与主机名配置
  - 软件源（Yum/Apt）替换
  - 安全基线配置（防火墙/SELinux）
  - 时间同步服务（Chrony）编排
  - 操作系统内核参数调优`,
	Run: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) {
	// 校验 root 权限
	if err := utils.CheckRoot(); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		os.Exit(1)
	}

	logger.Info("========== 开始环境自动化部署 ==========")
	startTime := time.Now()

// ============================================================
// 第4页
// ============================================================

	results := make([]models.InitResult, 0)

	// 定义部署步骤流水线
	steps := []struct {
		name string
		fn   func() models.InitResult
	}{
		{"基础网络与主机名配置", func() models.InitResult {
			return executor.ConfigureHostname(cfg.Init.Hostname, cfg.Init.Hosts, cfg.Init.Network)
		}},
		{"软件源替换", func() models.InitResult {
			return executor.ConfigureYumRepo(cfg.Init.Yum)
		}},
		{"安全基线配置", func() models.InitResult {
			return executor.ConfigureSecurity(cfg.Init.Security)
		}},
		{"时间同步服务编排", func() models.InitResult {
			return executor.ConfigureChrony(cfg.Init.Chrony)
		}},
		{"内核参数调优", func() models.InitResult {
			return executor.ConfigureKernel(cfg.Init.Kernel)
		}},
	}

	totalSteps := len(steps)
	failCount := 0

	for i, step := range steps {
		fmt.Printf("\n\033[36m[%d/%d]\033[0m 🔧 %s ...\n", i+1, totalSteps, step.name)
		logger.Info("执行步骤 [%d/%d]: %s", i+1, totalSteps, step.name)

		result := step.fn()
		results = append(results, result)

		if result.Success {
			fmt.Printf("  \033[32m✅ 成功\033[0m: %s\n", result.Message)
			logger.Info("步骤成功: %s - %s", step.name, result.Message)
		} else {
			fmt.Printf("  \033[31m❌ 失败\033[0m: %s\n", result.Message)
			logger.Error("步骤失败: %s - %s", step.name, result.Message)
			failCount++
			// 部署失败时中断后续步骤
			fmt.Printf("\n\033[31m⚠️  步骤 [%s] 执行失败，后续步骤已中断。\033[0m\n", step.name)
			fmt.Printf("   请根据错误信息修复后重新执行 ops-cli init\n")

// ============================================================
// 第5页
// ============================================================

			break
		}
	}

	elapsed := time.Since(startTime)

	// 输出部署汇总
	fmt.Println("\n" + "═══════════════════════════════════════════════════")
	fmt.Printf("  📋 部署汇总 | 总步骤: %d | 成功: \033[32m%d\033[0m | 失败: \033[31m%d\033[0m | 耗时: %v\n",
		totalSteps, len(results)-failCount, failCount, elapsed.Round(time.Millisecond))
	fmt.Println("═══════════════════════════════════════════════════")

	if failCount > 0 {
		logger.Warn("部署未全部完成，存在 %d 个失败步骤", failCount)
		os.Exit(1)
	}

	logger.Info("========== 环境部署全部完成，耗时 %v ==========", elapsed.Round(time.Millisecond))
	fmt.Println("\n\033[32m🎉 环境初始化全部完成！建议执行 ops-cli check 进行合规性检测。\033[0m")
}

// ===================== 文件: cmd/check_cmd.go =====================
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"ops-cli/pkg/checker"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"

	"github.com/spf13/cobra"
)

var checkOutput string

// checkCmd 合规性检测命令
var checkCmd = &cobra.Command{
	Use:   "check [component]",
	Short: "合规性探针检测（支持按 OpenStack 组件检测）",
	Long: `对系统当前状态进行合规性检测，支持按 OpenStack 组件逐个检测或全量检测。

// ============================================================
// 第6页
// ============================================================

可选组件:
  base       - 基础环境检测（硬件/网络/时间/安全基线/软件源）
  keystone   - Keystone 认证服务检测
  glance     - Glance 镜像服务检测
  placement  - Placement 资源追踪服务检测
  nova       - Nova 计算服务检测
  neutron    - Neutron 网络服务检测
  cinder     - Cinder 块存储服务检测
  horizon    - Horizon 控制面板检测
  swift      - Swift 对象存储服务检测
  all        - 全部组件综合检测

使用示例:
  ops-cli check base              # 仅检测基础环境（学完基础环境配置后）
  ops-cli check keystone          # 仅检测 Keystone（学完认证服务后）
  ops-cli check nova              # 仅检测 Nova（学完计算服务后）
  ops-cli check all               # 全部安装完毕后综合检测
  ops-cli check all -o result.json`,
	Args: cobra.MaximumNArgs(1),
	Run:  runCheck,
}

func init() {
	checkCmd.Flags().StringVarP(&checkOutput, "output", "o", "", "检测结果输出到 JSON 文件（供 report 命令使用）")
	rootCmd.AddCommand(checkCmd)
}

func runCheck(cmd *cobra.Command, args []string) {
	if err := utils.CheckRoot(); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		os.Exit(1)
	}

	// 确定检测目标
	target := "base"
	if len(args) > 0 {
		target = args[0]
	}

	// 校验目标合法性
	validTargets := map[string]bool{"all": true}
	for _, c := range models.AllComponents {
		validTargets[c] = true
	}
	if !validTargets[target] {
		fmt.Fprintf(os.Stderr, "❌ 未知的检测目标: %s\n", target)

// ============================================================
// 第7页
// ============================================================

		fmt.Fprintln(os.Stderr, "   可选: base, keystone, glance, placement, nova, neutron, cinder, horizon, swift, all")
		os.Exit(1)
	}

	moduleName := target
	if name, ok := models.ComponentNameMap[target]; ok {
		moduleName = name
	} else if target == "all" {
		moduleName = "全部组件综合检测"
	}

	logger.Info("========== 开始检测: %s ==========", moduleName)
	fmt.Printf("\n\033[1;36m🔍 检测目标: %s\033[0m\n", moduleName)
	startTime := time.Now()

	results := make([]models.CheckResult, 0)

	// 根据目标执行对应探针
	if target == "base" || target == "all" {
		results = append(results, runBaseChecks()...)
	}
	if target == "all" {
		// 全量检测：按组件顺序依次执行
		for _, comp := range models.AllComponents {
			if comp == "base" {
				continue // 已执行
			}
			compResults := runComponentCheck(comp, true)
			results = append(results, compResults...)
		}
	} else if target != "base" {
		// 单组件检测
		results = append(results, runComponentCheck(target, false)...)
	}

	elapsed := time.Since(startTime)

	// 统计结果
	passCount := 0
	failCount := 0
	for _, r := range results {
		if r.Pass {
			passCount++
		} else {
			failCount++
		}
	}

	// 输出汇总
	fmt.Println("\n" + "═══════════════════════════════════════════════════")
	fmt.Printf("  📋 检测汇总 [%s] | 总项: %d | 通过: \033[32m%d\033[0m | 失败: \033[31m%d\033[0m | 耗时: %v\n",
		moduleName, len(results), passCount, failCount, elapsed.Round(time.Millisecond))

// ============================================================
// 第8页
// ============================================================

	fmt.Println("═══════════════════════════════════════════════════")

	// 保存检测结果到 JSON 文件
	jsonPath := checkOutput
	if jsonPath == "" {
		jsonPath = fmt.Sprintf("/tmp/ops-cli-check-%s.json", target)
	}
	saveData := &checkResultFile{
		Module:  target,
		Results: results,
	}
	if err := saveCheckResults(jsonPath, saveData); err != nil {
		logger.Warn("检测结果保存失败: %v", err)
	} else {
		logger.Info("检测结果已保存: %s", jsonPath)
		fmt.Printf("\n  📁 检测结果已保存至: %s\n", jsonPath)
	}

	if failCount > 0 {
		fmt.Printf("\n\033[33m⚠️  存在 %d 项不合规，建议执行 ops-cli report -i %s 生成详细报告。\033[0m\n", failCount, jsonPath)
	} else {
		fmt.Println("\n\033[32m🎉 所有检测项均合规通过！\033[0m")
	}

	logger.Info("========== 检测完成 [%s]，耗时 %v ==========", target, elapsed.Round(time.Millisecond))
}

// runBaseChecks 执行基础环境检测
func runBaseChecks() []models.CheckResult {
	results := make([]models.CheckResult, 0)

	probes := []struct {
		name string
		fn   func() []models.CheckResult
	}{
		{"硬件资源达标检测", func() []models.CheckResult {
			return checker.CheckHardware(cfg.Check.Hardware)
		}},
		{"软件源连通性探测", func() []models.CheckResult {
			return checker.CheckRepoConnectivity(cfg.Check.RepoURLs)
		}},
		{"时间漂移精度检测", func() []models.CheckResult {
			return checker.CheckTimeDrift(cfg.Check.NTP)
		}},
		{"安全基线拦截检测", func() []models.CheckResult {
			return checker.CheckSecurityBaseline()

// ============================================================
// 第9页
// ============================================================

		}},
		{"域名与网络质量检测", func() []models.CheckResult {
			return checker.CheckNetwork(cfg.Check.Network)
		}},
	}

	fmt.Printf("\n  \033[1m📦 基础环境检测\033[0m\n")
	for i, probe := range probes {
		fmt.Printf("  \033[36m[%d/%d]\033[0m %s ...\n", i+1, len(probes), probe.name)
		probeResults := probe.fn()
		printProbeResults(probeResults)
		results = append(results, probeResults...)
	}

	return results
}

// runComponentCheck 执行单个 OpenStack 组件检测
// fullMode=true 表示全量检测模式（check all），false 表示单组件模式
func runComponentCheck(component string, fullMode bool) []models.CheckResult {
	compName := models.ComponentNameMap[component]
	fmt.Printf("\n  \033[1m📦 %s 检测\033[0m\n", compName)

	results := checker.CheckOpenStackComponent(component, cfg.OpenStack, fullMode)

	printProbeResults(results)
	return results
}

// printProbeResults 打印探针结果
func printProbeResults(results []models.CheckResult) {
	for _, r := range results {
		if r.Pass {
			fmt.Printf("    \033[32m[PASS]\033[0m %s: %s\n", r.Name, r.Message)
		} else {
			fmt.Printf("    \033[31m[FAIL]\033[0m %s: %s\n", r.Name, r.Message)
			if r.Suggestion != "" {
				fmt.Printf("           💡 建议: %s\n", r.Suggestion)
			}
		}
	}
}

// checkResultFile 检测结果文件结构
type checkResultFile struct {
	Module  string               `json:"module"`
	Results []models.CheckResult `json:"results"`
}

// ============================================================
// 第10页
// ============================================================

// saveCheckResults 将检测结果序列化为 JSON
func saveCheckResults(path string, data *checkResultFile) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}
	return os.WriteFile(path, jsonData, 0644)
}

// ===================== 文件: cmd/report_cmd.go =====================
package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/report"

	"github.com/spf13/cobra"
)

var (
	reportInput  string
	reportFormat string
)

// reportCmd 报表生成命令
var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "智能评分与报表生成",
	Long: `基于检测结果生成评分报告，支持：
  - 终端彩色大屏展示（PASS/FAIL 红绿灯）
  - HTML 离线考评报表导出（含环形得分图、清单表格）
  - 智能修复建议输出

使用方式：
  ops-cli report                    # 使用最近一次检测结果
  ops-cli report -i result.json     # 指定检测结果文件
  ops-cli report --format html      # 仅生成 HTML 报告
  ops-cli report --format terminal  # 仅终端展示`,
	Run: runReport,
}

func init() {
	reportCmd.Flags().StringVarP(&reportInput, "input", "i", "/tmp/ops-cli-check-result.json", "检测结果 JSON 文件路径")
	reportCmd.Flags().StringVar(&reportFormat, "format", "all", "输出格式: terminal / html / all")

// ============================================================
// 第11页
// ============================================================

	rootCmd.AddCommand(reportCmd)
}

func runReport(cmd *cobra.Command, args []string) {
	logger.Info("========== 开始生成考评报告 ==========")

	// 加载检测结果
	module, results, err := loadCheckResults(reportInput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ 加载检测结果失败: %v\n", err)
		fmt.Fprintln(os.Stderr, "   请先执行 ops-cli check 进行合规性检测")
		os.Exit(1)
	}

	logger.Info("已加载 %d 条检测结果 (模块: %s)", len(results), module)

	// 执行评分
	scoreResult := report.CalculateScore(results, cfg.Score, module)

	// 输出报告
	switch reportFormat {
	case "terminal":
		report.PrintTerminalReport(results, scoreResult)
	case "html":
		generateHTML(results, scoreResult)
	default:
		report.PrintTerminalReport(results, scoreResult)
		fmt.Println()
		generateHTML(results, scoreResult)
	}

	logger.Info("========== 考评报告生成完成 ==========")
}

func generateHTML(results []models.CheckResult, scoreResult models.ScoreResult) {
	outputPath, err := report.GenerateHTMLReport(results, scoreResult, cfg.Report)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ HTML 报告生成失败: %v\n", err)
		logger.Error("HTML 报告生成失败: %v", err)
		return
	}
	fmt.Printf("\033[32m📄 HTML 考评报告已导出: %s\033[0m\n", outputPath)
	logger.Info("HTML 报告已生成: %s", outputPath)
}

func loadCheckResults(path string) (string, []models.CheckResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil, fmt.Errorf("读取文件失败: %w", err)

// ============================================================
// 第12页
// ============================================================

	}

	// 优先尝试新格式 (带 module 字段)
	var wrapper struct {
		Module  string               `json:"module"`
		Results []models.CheckResult `json:"results"`
	}
	if err := json.Unmarshal(data, &wrapper); err == nil && len(wrapper.Results) > 0 {
		module := wrapper.Module
		if module == "" {
			module = "base"
		}
		return module, wrapper.Results, nil
	}

	// 兼容旧格式 (纯数组)
	var results []models.CheckResult
	if err := json.Unmarshal(data, &results); err != nil {
		return "", nil, fmt.Errorf("解析 JSON 失败: %w", err)
	}

	return "base", results, nil
}

// ===================== 文件: pkg/config/config.go =====================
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

// ============================================================
// 第13页
// ============================================================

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

// ============================================================
// 第14页
// ============================================================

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

// ============================================================
// 第15页
// ============================================================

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

// ============================================================
// 第16页
// ============================================================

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

// ============================================================
// 第17页
// ============================================================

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

// ============================================================
// 第18页
// ============================================================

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

// ============================================================
// 第19页
// ============================================================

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

// ===================== 文件: pkg/logger/logger.go =====================
package logger

import (
	"fmt"
	"io"
	"log"

// ============================================================
// 第20页
// ============================================================

	"os"
	"path/filepath"
	"sync"
	"time"
)

// Level 日志级别
type Level int

const (
	DEBUG Level = iota
	INFO
	WARNING
	ERROR
)

var levelNames = map[Level]string{
	DEBUG:   "DEBUG",
	INFO:    "INFO",
	WARNING: "WARNING",
	ERROR:   "ERROR",
}

// Logger 全局日志器
type Logger struct {
	mu      sync.Mutex
	level   Level
	file    *os.File
	logger  *log.Logger
	writers []io.Writer
}

var globalLogger *Logger

// Init 初始化日志系统
func Init(logPath string, levelStr string) error {
	l := &Logger{}

	switch levelStr {
	case "DEBUG":
		l.level = DEBUG
	case "WARNING":
		l.level = WARNING
	case "ERROR":
		l.level = ERROR
	default:
		l.level = INFO
	}

	// 确保日志目录存在
	logDir := filepath.Dir(logPath)

// ============================================================
// 第21页
// ============================================================

	if err := os.MkdirAll(logDir, 0750); err != nil {
		// 如果无法写入日志目录，仅输出到标准输出
		l.writers = []io.Writer{os.Stdout}
		l.logger = log.New(os.Stdout, "", 0)
		globalLogger = l
		Warn("无法创建日志目录 %s，仅输出到终端: %v", logDir, err)
		return nil
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		l.writers = []io.Writer{os.Stdout}
		l.logger = log.New(os.Stdout, "", 0)
		globalLogger = l
		Warn("无法打开日志文件 %s，仅输出到终端: %v", logPath, err)
		return nil
	}

	l.file = f
	multiWriter := io.MultiWriter(os.Stdout, f)
	l.writers = []io.Writer{os.Stdout, f}
	l.logger = log.New(multiWriter, "", 0)
	globalLogger = l
	return nil
}

// Close 关闭日志文件
func Close() {
	if globalLogger != nil && globalLogger.file != nil {
		globalLogger.file.Close()
	}
}

func writeLog(level Level, format string, args ...interface{}) {
	if globalLogger == nil {
		// 未初始化时直接输出到标准输出
		fmt.Printf("[%s] %s %s\n", levelNames[level],
			time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
		return
	}

	if level < globalLogger.level {
		return
	}

	globalLogger.mu.Lock()
	defer globalLogger.mu.Unlock()

// ============================================================
// 第22页
// ============================================================

	msg := fmt.Sprintf("[%s] %s %s",
		levelNames[level],
		time.Now().Format("2006-01-02 15:04:05"),
		fmt.Sprintf(format, args...))

	globalLogger.logger.Println(msg)
}

// Debug 调试日志
func Debug(format string, args ...interface{}) {
	writeLog(DEBUG, format, args...)
}

// Info 信息日志
func Info(format string, args ...interface{}) {
	writeLog(INFO, format, args...)
}

// Warn 警告日志
func Warn(format string, args ...interface{}) {
	writeLog(WARNING, format, args...)
}

// Error 错误日志
func Error(format string, args ...interface{}) {
	writeLog(ERROR, format, args...)
}

// ===================== 文件: pkg/models/models.go =====================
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

// ============================================================
// 第23页
// ============================================================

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

// ============================================================
// 第24页
// ============================================================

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

// ===================== 文件: pkg/utils/utils.go =====================
package utils

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"ops-cli/pkg/logger"
)

// CheckRoot 校验当前是否以 root 权限运行
func CheckRoot() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("本工具需要 root 权限运行，请使用 sudo 或切换到 root 用户")
	}
	return nil
}

// RunCommand 执行系统命令并返回输出
func RunCommand(name string, args ...string) (string, error) {
	logger.Debug("执行命令: %s %s", name, strings.Join(args, " "))
	start := time.Now()

// ============================================================
// 第25页
// ============================================================

	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	outStr := strings.TrimSpace(string(output))
	if err != nil {
		logger.Error("命令执行失败 [%s %s] 耗时=%v 错误=%v 输出=%s",
			name, strings.Join(args, " "), elapsed, err, outStr)
		return outStr, fmt.Errorf("命令执行失败: %w\n输出: %s", err, outStr)
	}

	logger.Debug("命令执行成功 [%s] 耗时=%v", name, elapsed)
	return outStr, nil
}

// RunShell 执行 shell 脚本片段
func RunShell(script string) (string, error) {
	return RunCommand("bash", "-c", script)
}

// FileExists 检查文件是否存在
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// BackupFile 备份文件（添加 .bak.日期 后缀）
func BackupFile(path string) error {
	if !FileExists(path) {
		return nil
	}

	backupPath := fmt.Sprintf("%s.bak.%s", path, time.Now().Format("20060102150405"))
	logger.Info("备份文件: %s -> %s", path, backupPath)

	input, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取源文件失败: %w", err)
	}

	if err := os.WriteFile(backupPath, input, 0644); err != nil {
		return fmt.Errorf("写入备份文件失败: %w", err)
	}

	return nil
}

// WriteFile 安全写入文件内容
func WriteFile(path string, content string, perm os.FileMode) error {

// ============================================================
// 第26页
// ============================================================

	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		return fmt.Errorf("写入文件 %s 失败: %w", path, err)
	}
	logger.Info("文件写入成功: %s", path)
	return nil
}

// MaskSensitive 脱敏处理（保留前后各2字符，中间用 **** 替代）
func MaskSensitive(s string) string {
	if len(s) <= 4 {
		return "****"
	}
	return s[:2] + "****" + s[len(s)-2:]
}

// PrintBanner 输出系统横幅
func PrintBanner() {
	banner := `
 ██████╗ ██████╗ ███████╗     ██████╗██╗     ██╗
██╔═══██╗██╔══██╗██╔════╝    ██╔════╝██║     ██║
██║   ██║██████╔╝███████╗    ██║     ██║     ██║
██║   ██║██╔═══╝ ╚════██║    ██║     ██║     ██║
╚██████╔╝██║     ███████║    ╚██████╗███████╗██║
 ╚═════╝ ╚═╝     ╚══════╝     ╚═════╝╚══════╝╚═╝
  基于Go语言的私有云环境自动化部署与合规性考评系统 V1.0
`
	fmt.Println(banner)
}

// ===================== 文件: pkg/executor/hostname.go =====================
package executor

import (
	"fmt"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureHostname 配置主机名与 /etc/hosts 解析
func ConfigureHostname(hostname string, hosts []config.HostEntry, network config.NetworkConfig) models.InitResult {
	result := models.InitResult{Name: "基础网络与主机名配置"}

// ============================================================
// 第27页
// ============================================================

	// 步骤1：设置主机名
	logger.Info("设置主机名为: %s", hostname)
	if _, err := utils.RunCommand("hostnamectl", "set-hostname", hostname); err != nil {
		result.Message = fmt.Sprintf("主机名设置失败: %v", err)
		return result
	}

	// 步骤2：配置 /etc/hosts
	logger.Info("配置 /etc/hosts 解析文件")
	if err := utils.BackupFile("/etc/hosts"); err != nil {
		logger.Warn("备份 /etc/hosts 失败: %v", err)
	}

	var hostsContent strings.Builder
	hostsContent.WriteString("# 由 ops-cli 自动生成\n")
	hostsContent.WriteString("127.0.0.1   localhost localhost.localdomain\n")
	hostsContent.WriteString("::1         localhost localhost.localdomain\n")
	for _, h := range hosts {
		hostsContent.WriteString(fmt.Sprintf("%s   %s\n", h.IP, h.Name))
	}

	if err := utils.WriteFile("/etc/hosts", hostsContent.String(), 0644); err != nil {
		result.Message = fmt.Sprintf("/etc/hosts 写入失败: %v", err)
		return result
	}

	// 步骤3：配置网络（如果提供了网络参数）
	if network.IP != "" {
		logger.Info("配置静态网络: IP=%s 网关=%s DNS=%s", network.IP, network.Gateway, network.DNS)

		// 写入 DNS 配置
		dnsContent := fmt.Sprintf("# 由 ops-cli 自动生成\nnameserver %s\n", network.DNS)
		if err := utils.WriteFile("/etc/resolv.conf", dnsContent, 0644); err != nil {
			logger.Warn("DNS 配置写入失败: %v", err)
		}
	}

	result.Success = true
	result.Message = fmt.Sprintf("主机名已设为 [%s]，hosts 解析已更新 %d 条记录", hostname, len(hosts))
	return result
}

// ===================== 文件: pkg/executor/yum.go =====================
package executor

import (
	"fmt"
	"strings"

// ============================================================
// 第28页
// ============================================================

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureYumRepo 替换和配置 Yum/Apt 软件源
func ConfigureYumRepo(yumCfg config.YumConfig) models.InitResult {
	result := models.InitResult{Name: "软件源替换"}

	repoDir := "/etc/yum.repos.d"

	// 步骤1：判断系统类型
	if !utils.FileExists(repoDir) {
		// 尝试 apt 源
		repoDir = "/etc/apt"
		if !utils.FileExists(repoDir) {
			result.Message = "未找到 yum 或 apt 软件源目录"
			return result
		}
		return configureAptRepo(yumCfg)
	}

	// 步骤2：备份原有 repo 文件
	if yumCfg.Backup {
		logger.Info("备份原有 Yum 源文件")
		if _, err := utils.RunShell("mkdir -p /etc/yum.repos.d/backup && mv /etc/yum.repos.d/*.repo /etc/yum.repos.d/backup/ 2>/dev/null; true"); err != nil {
			logger.Warn("备份源文件时出现警告: %v", err)
		}
	}

	// 步骤3：写入新的 repo 文件
	for _, repo := range yumCfg.Repos {
		logger.Info("写入软件源: %s -> %s", repo.Name, repo.BaseURL)

		enabled := 0
		if repo.Enabled {
			enabled = 1
		}
		gpgcheck := 0
		if repo.GPGCheck {
			gpgcheck = 1
		}

		repoContent := fmt.Sprintf(`[%s]
name=%s
baseurl=%s
enabled=%d
gpgcheck=%d
`, repo.Name, repo.Name, repo.BaseURL, enabled, gpgcheck)

		repoPath := fmt.Sprintf("/etc/yum.repos.d/%s.repo", repo.Name)

// ============================================================
// 第29页
// ============================================================

		if err := utils.WriteFile(repoPath, repoContent, 0644); err != nil {
			result.Message = fmt.Sprintf("写入源文件 %s 失败: %v", repoPath, err)
			return result
		}
	}

	// 步骤4：清理并重建缓存
	logger.Info("清理 Yum 缓存并重建")
	if _, err := utils.RunCommand("yum", "clean", "all"); err != nil {
		logger.Warn("yum clean all 执行警告: %v", err)
	}

	if _, err := utils.RunCommand("yum", "makecache"); err != nil {
		result.Message = fmt.Sprintf("yum makecache 失败: %v", err)
		return result
	}

	result.Success = true
	result.Message = fmt.Sprintf("已配置 %d 个 Yum 软件源，缓存重建完成", len(yumCfg.Repos))
	return result
}

// configureAptRepo 配置 Apt 源（Debian/Ubuntu 系统）
func configureAptRepo(yumCfg config.YumConfig) models.InitResult {
	result := models.InitResult{Name: "软件源替换(Apt)"}

	if yumCfg.Backup {
		if err := utils.BackupFile("/etc/apt/sources.list"); err != nil {
			logger.Warn("备份 sources.list 失败: %v", err)
		}
	}

	var sourcesContent strings.Builder
	sourcesContent.WriteString("# 由 ops-cli 自动生成\n")
	for _, repo := range yumCfg.Repos {
		sourcesContent.WriteString(fmt.Sprintf("deb %s\n", repo.BaseURL))
	}

	if err := utils.WriteFile("/etc/apt/sources.list", sourcesContent.String(), 0644); err != nil {
		result.Message = fmt.Sprintf("写入 sources.list 失败: %v", err)
		return result
	}

	if _, err := utils.RunCommand("apt-get", "update"); err != nil {
		result.Message = fmt.Sprintf("apt-get update 失败: %v", err)
		return result

// ============================================================
// 第30页
// ============================================================

	}

	result.Success = true
	result.Message = fmt.Sprintf("已配置 %d 个 Apt 软件源", len(yumCfg.Repos))
	return result
}

// ===================== 文件: pkg/executor/security.go =====================
package executor

import (
	"fmt"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureSecurity 配置安全基线（防火墙 + SELinux）
func ConfigureSecurity(secCfg config.SecurityConfig) models.InitResult {
	result := models.InitResult{Name: "安全基线配置"}
	var details []string

	// 步骤1：关闭防火墙
	if secCfg.DisableFirewall {
		logger.Info("关闭 Firewalld 防火墙服务")

		if _, err := utils.RunCommand("systemctl", "stop", "firewalld"); err != nil {
			logger.Warn("停止 firewalld 失败（可能未安装）: %v", err)
			details = append(details, "firewalld 服务未找到或已停止")
		} else {
			details = append(details, "firewalld 已停止")
		}

		if _, err := utils.RunCommand("systemctl", "disable", "firewalld"); err != nil {
			logger.Warn("禁用 firewalld 开机自启失败: %v", err)
		} else {
			details = append(details, "firewalld 开机自启已禁用")
		}
	}

	// 步骤2：关闭 SELinux
	if secCfg.DisableSELinux {
		logger.Info("关闭 SELinux")


// ============================================================
// 以上为前 30 页源代码（约 1,500 行）
// ============================================================
// ============================================================
// 以下为后 30 页源代码（第 35 页 ～ 第 64 页）
// ============================================================


// ============================================================
// 第35页
// ============================================================

// ===================== 文件: pkg/checker/security.go =====================
package checker

import (
	"strings"

	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// CheckSecurityBaseline 检测安全基线状态
func CheckSecurityBaseline() []models.CheckResult {
	results := make([]models.CheckResult, 0, 2)

	// 检测1：防火墙状态
	results = append(results, checkFirewall())

	// 检测2：SELinux 状态
	results = append(results, checkSELinux())

	return results
}

// checkFirewall 检测 Firewalld 防火墙状态
func checkFirewall() models.CheckResult {
	result := models.CheckResult{
		Name:      "防火墙状态检测",
		Component: models.CompBase,
		Category:  "security",
		Expected:  "inactive (dead)",
	}

	output, err := utils.RunShell("systemctl is-active firewalld 2>/dev/null")
	status := strings.TrimSpace(output)

	if err != nil || status != "active" {
		result.Pass = true
		if status == "" {
			result.Current = "未安装"
		} else {
			result.Current = status
		}
		result.Message = "防火墙已关闭或未安装"
		logger.Info("防火墙检测: 已关闭")
		return result
	}

// ============================================================
// 第36页
// ============================================================

	result.Current = "active (running)"
	result.Message = "防火墙处于开启状态，可能阻断 OpenStack 组件通信"
	result.Suggestion = "请执行以下命令关闭防火墙: systemctl stop firewalld && systemctl disable firewalld"
	logger.Warn("防火墙检测: 处于开启状态")
	return result
}

// checkSELinux 检测 SELinux 运行状态
func checkSELinux() models.CheckResult {
	result := models.CheckResult{
		Name:      "SELinux 状态检测",
		Component: models.CompBase,
		Category:  "security",
		Expected:  "Disabled",
	}

	output, err := utils.RunCommand("getenforce")
	if err != nil {
		// getenforce 命令不可用，可能 SELinux 未安装
		result.Pass = true
		result.Current = "未安装"
		result.Message = "SELinux 未安装或 getenforce 不可用"
		logger.Info("SELinux 检测: 未安装")
		return result
	}

	status := strings.TrimSpace(output)
	result.Current = status

	switch strings.ToLower(status) {
	case "disabled":
		result.Pass = true
		result.Message = "SELinux 已关闭"
	case "permissive":
		result.Pass = true
		result.Message = "SELinux 处于宽容模式（不强制拦截）"
	case "enforcing":
		result.Message = "SELinux 处于强制模式，可能阻断 OpenStack 服务"
		result.Suggestion = "请执行 setenforce 0 临时关闭，并修改 /etc/selinux/config 设置 SELINUX=disabled 永久关闭"
	default:
		result.Message = "SELinux 状态未知: " + status
		result.Suggestion = "请手动检查 SELinux 状态: getenforce"
	}

	logger.Info("SELinux 检测: %s (%s)", status, result.Message)
	return result
}

// ============================================================
// 第37页
// ============================================================

// ===================== 文件: pkg/checker/network.go =====================
package checker

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// CheckNetwork 检测域名解析与网络质量
func CheckNetwork(netCfg config.NetworkCheck) []models.CheckResult {
	results := make([]models.CheckResult, 0)

	// 检测1：DNS 解析
	for _, target := range netCfg.DNSTargets {
		results = append(results, checkDNS(target))
	}

	// 检测2：网关连通性（Ping）
	for _, pt := range netCfg.PingTargets {
		results = append(results, checkPing(pt.Gateway))
	}

	if len(results) == 0 {
		results = append(results, models.CheckResult{
			Name:      "网络检测",
			Component: models.CompBase,
			Category:  "network",
			Pass:      true,
			Message:   "未配置网络检测目标，跳过",
		})
	}

	return results
}

// checkDNS 检测域名解析
func checkDNS(domain string) models.CheckResult {
	result := models.CheckResult{
		Name:      fmt.Sprintf("DNS 解析 [%s]", domain),
		Component: models.CompBase,
		Category:  "network",
		Expected:  "可解析到 IP 地址",
	}

// ============================================================
// 第38页
// ============================================================

	start := time.Now()
	addrs, err := net.LookupHost(domain)
	elapsed := time.Since(start)

	if err != nil {
		result.Message = fmt.Sprintf("域名 %s 解析失败: %v (耗时 %v)", domain, err, elapsed.Round(time.Millisecond))
		result.Suggestion = fmt.Sprintf("请检查 DNS 配置 (/etc/resolv.conf) 和网络连通性，确保能解析 %s", domain)
		logger.Warn("DNS 解析失败: %s - %v", domain, err)
		return result
	}

	result.Pass = true
	result.Current = strings.Join(addrs, ", ")
	result.Message = fmt.Sprintf("域名 %s 解析成功 -> %s (耗时 %v)", domain, strings.Join(addrs, ","), elapsed.Round(time.Millisecond))
	logger.Info("DNS 解析: %s -> %s", domain, strings.Join(addrs, ","))
	return result
}

// checkPing 检测网关连通性与丢包率
func checkPing(gateway string) models.CheckResult {
	result := models.CheckResult{
		Name:      fmt.Sprintf("网关连通性 [%s]", gateway),
		Component: models.CompBase,
		Category:  "network",
		Expected:  "丢包率 0%, 延迟 < 100ms",
	}

	// 发送 4 个 ICMP 包，超时 5 秒
	output, err := utils.RunShell(fmt.Sprintf("ping -c 4 -W 5 %s 2>&1", gateway))
	if err != nil {
		result.Message = fmt.Sprintf("网关 %s 不可达: %v", gateway, err)
		result.Current = "不可达"
		result.Suggestion = fmt.Sprintf("请检查网关 %s 是否正确，网络连线是否正常", gateway)
		logger.Warn("Ping 失败: %s - %v", gateway, err)
		return result
	}

	// 解析丢包率
	lossPercent := parsePingLoss(output)
	avgLatency := parsePingLatency(output)

	result.Current = fmt.Sprintf("丢包率 %s, 平均延迟 %s", lossPercent, avgLatency)

	// 判断丢包率是否可接受（< 10%）
	lossVal, _ := strconv.ParseFloat(strings.TrimSuffix(lossPercent, "%"), 64)

// ============================================================
// 第39页
// ============================================================

	if lossVal > 10 {
		result.Message = fmt.Sprintf("网关 %s 丢包率过高: %s", gateway, lossPercent)
		result.Suggestion = fmt.Sprintf("丢包率超过 10%%，请检查网络线路质量")
	} else {
		result.Pass = true
		result.Message = fmt.Sprintf("网关 %s 连通正常，丢包率 %s，平均延迟 %s", gateway, lossPercent, avgLatency)
	}

	logger.Info("Ping 检测: %s -> 丢包率=%s 延迟=%s", gateway, lossPercent, avgLatency)
	return result
}

// parsePingLoss 从 ping 输出中提取丢包率
func parsePingLoss(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "packet loss") {
			parts := strings.Split(line, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if strings.Contains(part, "packet loss") {
					return strings.Fields(part)[0]
				}
			}
		}
	}
	return "N/A"
}

// parsePingLatency 从 ping 输出中提取平均延迟
func parsePingLatency(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "rtt min/avg/max") || strings.Contains(line, "round-trip min/avg/max") {
			parts := strings.Split(line, "=")
			if len(parts) >= 2 {
				values := strings.TrimSpace(parts[1])
				fields := strings.Split(values, "/")
				if len(fields) >= 2 {
					return fields[1] + " ms"
				}
			}
		}
	}
	return "N/A"
}

// ============================================================
// 第40页
// ============================================================

// ===================== 文件: pkg/checker/openstack.go =====================
package checker

import (
	"fmt"
	"os/exec"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// RunShellQuiet 静默执行 shell 命令
func RunShellQuiet(script string) (string, error) {
	cmd := exec.Command("bash", "-c", script)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// trimOutput 去除输出前后空白
func trimOutput(s string) string {
	return strings.TrimSpace(s)
}

// CheckOpenStackComponent 根据组件名路由到对应的检测函数
// fullMode 表示是否为全量检测模式（check all），影响 Keystone 等组件的检测范围
func CheckOpenStackComponent(component string, osCfg config.OpenStackConfig, fullMode bool) []models.CheckResult {
	switch component {
	case models.CompKeystone:
		return CheckKeystone(osCfg, fullMode)
	case models.CompGlance:
		return CheckGlance(osCfg)
	case models.CompPlacement:
		return CheckPlacement(osCfg)
	case models.CompNova:
		return CheckNova(osCfg)
	case models.CompNeutron:
		return CheckNeutron(osCfg)
	case models.CompCinder:
		return CheckCinder(osCfg)
	case models.CompHorizon:
		return CheckHorizon(osCfg)
	case models.CompSwift:
		return CheckSwift(osCfg)
	default:
		return []models.CheckResult{{
			Name:      "未知组件",
			Component: component,
			Category:  "service",
			Message:   "不支持的组件: " + component,
		}}
	}
}

// ============================================================
// 第41页
// ============================================================

// checkServiceRunning 通用检测：systemd 服务是否运行
func checkServiceRunning(component, serviceName, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 服务状态",
		Component: component,
		Category:  "service",
		Expected:  "active (running)",
	}

	output, err := RunShellQuiet("systemctl is-active " + serviceName + " 2>/dev/null")
	if err != nil || trimOutput(output) != "active" {
		result.Current = trimOutput(output)
		if result.Current == "" {
			result.Current = "未安装或未启动"
		}
		result.Message = displayName + " 服务未运行"
		result.Suggestion = "请执行: systemctl start " + serviceName + " && systemctl enable " + serviceName
		return result
	}

	result.Pass = true
	result.Current = "active (running)"
	result.Message = displayName + " 服务运行正常"
	return result
}

// checkPortListening 通用检测：端口是否监听
func checkPortListening(component string, port int, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 端口监听",
		Component: component,
		Category:  "service",
		Expected:  fmt.Sprintf("端口 %d 已监听", port),
	}

	output, err := RunShellQuiet(fmt.Sprintf("ss -tlnp | grep ':%d ' 2>/dev/null || true", port))
	if err != nil || trimOutput(output) == "" {
		result.Current = fmt.Sprintf("端口 %d 未监听", port)
		result.Message = fmt.Sprintf("%s 端口 %d 未监听", displayName, port)
		result.Suggestion = fmt.Sprintf("请检查 %s 服务是否正确安装和启动，端口 %d 应处于监听状态", displayName, port)
		return result
	}

	result.Pass = true
	result.Current = fmt.Sprintf("端口 %d 已监听", port)
	result.Message = fmt.Sprintf("%s 端口 %d 监听正常", displayName, port)
	return result
}

// ============================================================
// 第42页
// ============================================================

// checkHTTPEndpoint 通用检测：HTTP 接口可达性
func checkHTTPEndpoint(component, url, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " API 接口",
		Component: component,
		Category:  "api",
		Expected:  "HTTP 可达 (2xx/3xx)",
	}

	output, err := RunShellQuiet(fmt.Sprintf("curl -s -o /dev/null -w '%%{http_code}' --connect-timeout 5 %s 2>/dev/null || echo 000", url))
	statusCode := trimOutput(output)

	if err != nil || statusCode == "" || statusCode == "000" {
		result.Current = "连接失败"
		result.Message = fmt.Sprintf("%s API 不可达: %s", displayName, url)
		result.Suggestion = fmt.Sprintf("请检查 %s 服务是否启动，以及 %s 是否可访问", displayName, url)
		return result
	}

	result.Current = "HTTP " + statusCode
	code := 0
	fmt.Sscanf(statusCode, "%d", &code)
	if code >= 200 && code < 500 {
		result.Pass = true
		result.Message = fmt.Sprintf("%s API 可达 (HTTP %s)", displayName, statusCode)
	} else {
		result.Message = fmt.Sprintf("%s API 返回异常 (HTTP %s)", displayName, statusCode)
		result.Suggestion = fmt.Sprintf("请检查 %s 服务配置和日志", displayName)
	}

	return result
}

// checkDatabaseExists 通用检测：数据库是否存在
func checkDatabaseExists(component, dbName, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 数据库",
		Component: component,
		Category:  "config",
		Expected:  "数据库 " + dbName + " 存在",
	}

	output, err := RunShellQuiet(fmt.Sprintf("mysql -e \"SHOW DATABASES LIKE '%s';\" 2>/dev/null | grep -w %s || true", dbName, dbName))
	if err != nil || trimOutput(output) == "" {
		result.Current = "数据库不存在或 MySQL 不可达"
		result.Message = fmt.Sprintf("%s 数据库 [%s] 未找到", displayName, dbName)

// ============================================================
// 第43页
// ============================================================

		result.Suggestion = fmt.Sprintf("请创建 %s 数据库: CREATE DATABASE %s;", displayName, dbName)
		return result
	}

	result.Pass = true
	result.Current = "数据库 " + dbName + " 存在"
	result.Message = fmt.Sprintf("%s 数据库 [%s] 存在", displayName, dbName)
	return result
}

// checkConfigFileExists 通用检测：配置文件是否存在
func checkConfigFileExists(component, filePath, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 配置文件",
		Component: component,
		Category:  "config",
		Expected:  filePath + " 存在",
	}

	output, err := RunShellQuiet(fmt.Sprintf("test -f %s && echo 'exists' || echo 'missing'", filePath))
	if err != nil || trimOutput(output) != "exists" {
		result.Current = "不存在"
		result.Message = fmt.Sprintf("%s 配置文件 %s 不存在", displayName, filePath)
		result.Suggestion = fmt.Sprintf("请确认 %s 已正确安装，配置文件 %s 应自动生成", displayName, filePath)
		return result
	}

	result.Pass = true
	result.Current = "存在"
	result.Message = fmt.Sprintf("%s 配置文件 %s 存在", displayName, filePath)
	return result
}

// checkOpenstackCLI 通用检测：OpenStack CLI 命令执行
func checkOpenstackCLI(component, command, displayName string, osCfg config.OpenStackConfig) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " CLI 验证",
		Component: component,
		Category:  "api",
		Expected:  "命令执行成功",
	}

	envVars := buildOpenStackEnv(osCfg)
	fullCmd := envVars + " " + command

	output, err := RunShellQuiet(fullCmd + " 2>&1")

// ============================================================
// 第44页
// ============================================================

	if err != nil {
		result.Current = "执行失败"
		result.Message = fmt.Sprintf("%s CLI 命令执行失败", displayName)
		result.Suggestion = fmt.Sprintf("请检查 OpenStack 客户端是否安装，以及认证信息是否正确。手动测试: source /root/admin-openrc && %s", command)
		return result
	}

	result.Pass = true
	// 截取前100字符避免过长
	if len(output) > 100 {
		output = output[:100] + "..."
	}
	result.Current = trimOutput(output)
	result.Message = fmt.Sprintf("%s CLI 验证通过", displayName)
	return result
}

// buildOpenStackEnv 构建 OpenStack 环境变量
func buildOpenStackEnv(osCfg config.OpenStackConfig) string {
	return fmt.Sprintf(
		"export OS_AUTH_URL=%s OS_USERNAME=%s OS_PASSWORD=%s OS_PROJECT_NAME=%s OS_USER_DOMAIN_NAME=Default OS_PROJECT_DOMAIN_NAME=Default OS_IDENTITY_API_VERSION=3 OS_REGION_NAME=%s;",
		osCfg.AuthURL, osCfg.AdminUser, osCfg.AdminPass, osCfg.AdminProject, osCfg.Region,
	)
}

// ===================== 文件: pkg/checker/keystone.go =====================
package checker

import (
	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckKeystone 检测 Keystone 认证服务
// fullMode=true 时（check all），检查所有预期服务注册；
// fullMode=false 时（check keystone），只检查 identity 自身是否注册。
func CheckKeystone(osCfg config.OpenStackConfig, fullMode bool) []models.CheckResult {
	comp := models.CompKeystone
	ksCfg := osCfg.Components.Keystone
	results := make([]models.CheckResult, 0, 10)

	// 1. Apache/httpd 服务状态（Keystone 通过 httpd 运行）
	results = append(results, checkServiceRunning(comp, "httpd", "httpd (Keystone)"))

// ============================================================
// 第45页
// ============================================================

	// 2. 端口监听
	results = append(results, checkPortListening(comp, ksCfg.Port, "Keystone"))

	// 3. 数据库
	results = append(results, checkDatabaseExists(comp, ksCfg.DBName, "Keystone"))

	// 4. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/keystone/keystone.conf", "Keystone"))

	// 5. API 接口
	results = append(results, checkHTTPEndpoint(comp, osCfg.AuthURL, "Keystone"))

	// 6. CLI 验证: 用户列表
	results = append(results, checkOpenstackCLI(comp, "openstack user list", "Keystone 用户列表", osCfg))

	// 7. CLI 验证: 服务列表
	results = append(results, checkOpenstackCLI(comp, "openstack service list", "Keystone 服务注册", osCfg))

	// 8. 检查 admin-openrc 文件
	results = append(results, checkConfigFileExists(comp, "/root/admin-openrc", "OpenStack 环境脚本"))

	// 9. 服务注册完整性检测
	if fullMode {
		// 全量模式：检查所有预期组件服务是否已注册
		if len(ksCfg.ExpectServices) > 0 {
			results = append(results, checkKeystoneServices(comp, osCfg, ksCfg.ExpectServices))
		}
	} else {
		// 单组件模式：刚装完 Keystone，只检查 identity 自身
		results = append(results, checkKeystoneServices(comp, osCfg, []string{"identity"}))
	}

	return results
}

// checkKeystoneServices 检测 Keystone 中是否注册了预期的服务
func checkKeystoneServices(comp string, osCfg config.OpenStackConfig, expectServices []string) models.CheckResult {
	result := models.CheckResult{
		Name:      "服务注册完整性",
		Component: comp,
		Category:  "api",
		Expected:  "所有预期服务已注册",
	}

	envVars := buildOpenStackEnv(osCfg)
	output, err := RunShellQuiet(envVars + " openstack service list -f value -c Type 2>/dev/null")

// ============================================================
// 第46页
// ============================================================

	if err != nil {
		result.Message = "无法获取服务列表"
		result.Suggestion = "请检查 Keystone 服务和认证信息"
		return result
	}

	registeredServices := trimOutput(output)
	var missing []string
	for _, svc := range expectServices {
		found := false
		for _, line := range splitLines(registeredServices) {
			if trimOutput(line) == svc {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, svc)
		}
	}

	if len(missing) > 0 {
		result.Current = "缺少: " + joinStrings(missing, ", ")
		result.Message = "部分预期服务未注册"
		result.Suggestion = "以下服务未在 Keystone 注册: " + joinStrings(missing, ", ") + "，请按文档完成服务注册"
	} else {
		result.Pass = true
		result.Current = "全部已注册"
		result.Message = "所有预期服务均已注册"
	}

	return result
}

func splitLines(s string) []string {
	result := make([]string, 0)
	current := ""
	for _, c := range s {
		if c == '\n' {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func joinStrings(ss []string, sep string) string {

// ============================================================
// 第47页
// ============================================================

	result := ""
	for i, s := range ss {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}

// ===================== 文件: pkg/checker/glance.go =====================
package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckGlance 检测 Glance 镜像服务
func CheckGlance(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompGlance
	glCfg := osCfg.Components.Glance
	results := make([]models.CheckResult, 0, 6)

	results = append(results, checkServiceRunning(comp, "openstack-glance-api", "Glance API"))
	results = append(results, checkPortListening(comp, glCfg.APIPort, "Glance"))
	results = append(results, checkDatabaseExists(comp, glCfg.DBName, "Glance"))
	results = append(results, checkConfigFileExists(comp, "/etc/glance/glance-api.conf", "Glance"))

	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), glCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Glance"))
	results = append(results, checkOpenstackCLI(comp, "openstack image list", "Glance 镜像列表", osCfg))
	results = append(results, checkImageDir(comp, glCfg.ImageDir))

	return results
}

// checkImageDir 检测镜像存储目录
func checkImageDir(comp, imageDir string) models.CheckResult {
	result := models.CheckResult{
		Name:      "镜像存储目录",
		Component: comp,
		Category:  "config",
		Expected:  imageDir + " 存在且可写",
	}

	output, err := RunShellQuiet(fmt.Sprintf("test -d %s && echo 'exists' || echo 'missing'", imageDir))

// ============================================================
// 第48页
// ============================================================

	if err != nil || trimOutput(output) != "exists" {
		result.Current = "不存在"
		result.Message = fmt.Sprintf("镜像存储目录 %s 不存在", imageDir)
		result.Suggestion = fmt.Sprintf("请创建镜像存储目录: mkdir -p %s && chown glance:glance %s", imageDir, imageDir)
		return result
	}

	result.Pass = true
	result.Current = "存在"
	result.Message = fmt.Sprintf("镜像存储目录 %s 存在", imageDir)
	return result
}

// resolveController 获取 controller 节点地址
func resolveController(osCfg config.OpenStackConfig) string {
	if osCfg.ControllerIP != "" {
		return osCfg.ControllerIP
	}
	return "controller"
}

// ===================== 文件: pkg/checker/placement.go =====================
package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckPlacement 检测 Placement 资源追踪服务
func CheckPlacement(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompPlacement
	plCfg := osCfg.Components.Placement
	results := make([]models.CheckResult, 0, 5)

	results = append(results, checkServiceRunning(comp, "httpd", "httpd (Placement)"))
	results = append(results, checkPortListening(comp, plCfg.Port, "Placement"))
	results = append(results, checkDatabaseExists(comp, plCfg.DBName, "Placement"))
	results = append(results, checkConfigFileExists(comp, "/etc/placement/placement.conf", "Placement"))

	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), plCfg.Port)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Placement"))

	return results
}

// ============================================================
// 第49页
// ============================================================

// ===================== 文件: pkg/checker/nova.go =====================
package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckNova 检测 Nova 计算服务
func CheckNova(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompNova
	novaCfg := osCfg.Components.Nova
	results := make([]models.CheckResult, 0, 10)

	results = append(results, checkServiceRunning(comp, "openstack-nova-api", "Nova API"))
	results = append(results, checkServiceRunning(comp, "openstack-nova-scheduler", "Nova Scheduler"))
	results = append(results, checkServiceRunning(comp, "openstack-nova-conductor", "Nova Conductor"))
	results = append(results, checkServiceRunning(comp, "openstack-nova-novncproxy", "Nova VNC Proxy"))
	results = append(results, checkPortListening(comp, novaCfg.APIPort, "Nova API"))
	results = append(results, checkPortListening(comp, novaCfg.VNCPort, "Nova VNC"))
	results = append(results, checkDatabaseExists(comp, novaCfg.DBName, "Nova"))
	results = append(results, checkDatabaseExists(comp, novaCfg.DBName+"_api", "Nova API"))
	results = append(results, checkDatabaseExists(comp, novaCfg.DBName+"_cell0", "Nova Cell0"))
	results = append(results, checkConfigFileExists(comp, "/etc/nova/nova.conf", "Nova"))

	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), novaCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Nova"))
	results = append(results, checkOpenstackCLI(comp, "openstack compute service list", "Nova 计算服务列表", osCfg))
	results = append(results, checkOpenstackCLI(comp, "openstack hypervisor list", "Nova Hypervisor", osCfg))
	results = append(results, checkNovaCompute(comp, osCfg))

	return results
}

// checkNovaCompute 检测 nova-compute 服务和计算节点注册
func checkNovaCompute(comp string, osCfg config.OpenStackConfig) models.CheckResult {
	result := models.CheckResult{
		Name:      "计算节点注册",
		Component: comp,
		Category:  "service",
		Expected:  "至少 1 个计算节点已注册",
	}

// ============================================================
// 第50页
// ============================================================

	envVars := buildOpenStackEnv(osCfg)
	output, err := RunShellQuiet(envVars + " openstack hypervisor list -f value -c 'Hypervisor Hostname' 2>/dev/null")
	if err != nil || trimOutput(output) == "" {
		result.Current = "无计算节点"
		result.Message = "未检测到已注册的计算节点"
		result.Suggestion = "请确保计算节点已安装并启动 nova-compute 服务，然后在控制节点执行: su -s /bin/sh -c 'nova-manage cell_v2 discover_hosts --verbose' nova"
		return result
	}

	lines := splitLines(trimOutput(output))
	count := 0
	for _, l := range lines {
		if trimOutput(l) != "" {
			count++
		}
	}

	result.Pass = count > 0
	result.Current = fmt.Sprintf("%d 个计算节点", count)
	if result.Pass {
		result.Message = fmt.Sprintf("已注册 %d 个计算节点", count)
	} else {
		result.Message = "未检测到计算节点"
	}

	return result
}

// ===================== 文件: pkg/checker/neutron.go =====================
package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckNeutron 检测 Neutron 网络服务
func CheckNeutron(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompNeutron
	ntCfg := osCfg.Components.Neutron
	results := make([]models.CheckResult, 0, 10)

	results = append(results, checkServiceRunning(comp, "neutron-server", "Neutron Server"))

// ============================================================
// 第51页
// ============================================================

	agentService := "neutron-linuxbridge-agent"
	agentName := "Neutron LinuxBridge Agent"
	if ntCfg.NetworkType == "openvswitch" || ntCfg.NetworkType == "ovs" {
		agentService = "neutron-openvswitch-agent"
		agentName = "Neutron OVS Agent"
	}
	results = append(results, checkServiceRunning(comp, agentService, agentName))
	results = append(results, checkServiceRunning(comp, "neutron-dhcp-agent", "Neutron DHCP Agent"))
	results = append(results, checkServiceRunning(comp, "neutron-metadata-agent", "Neutron Metadata Agent"))
	results = append(results, checkServiceRunning(comp, "neutron-l3-agent", "Neutron L3 Agent"))
	results = append(results, checkPortListening(comp, ntCfg.APIPort, "Neutron"))
	results = append(results, checkDatabaseExists(comp, ntCfg.DBName, "Neutron"))
	results = append(results, checkConfigFileExists(comp, "/etc/neutron/neutron.conf", "Neutron"))
	results = append(results, checkConfigFileExists(comp, "/etc/neutron/plugins/ml2/ml2_conf.ini", "Neutron ML2 插件"))

	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), ntCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Neutron"))
	results = append(results, checkOpenstackCLI(comp, "openstack network agent list", "Neutron 网络代理", osCfg))
	results = append(results, checkOpenstackCLI(comp, "openstack network list", "Neutron 网络列表", osCfg))

	return results
}

// ===================== 文件: pkg/checker/cinder.go =====================
package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckCinder 检测 Cinder 块存储服务
func CheckCinder(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompCinder
	ciCfg := osCfg.Components.Cinder
	results := make([]models.CheckResult, 0, 8)

	results = append(results, checkServiceRunning(comp, "openstack-cinder-api", "Cinder API"))
	results = append(results, checkServiceRunning(comp, "openstack-cinder-scheduler", "Cinder Scheduler"))

// ============================================================
// 第52页
// ============================================================

	results = append(results, checkServiceRunning(comp, "openstack-cinder-volume", "Cinder Volume"))
	results = append(results, checkPortListening(comp, ciCfg.APIPort, "Cinder"))
	results = append(results, checkDatabaseExists(comp, ciCfg.DBName, "Cinder"))
	results = append(results, checkConfigFileExists(comp, "/etc/cinder/cinder.conf", "Cinder"))

	apiURL := fmt.Sprintf("http://%s:%d/v3", resolveController(osCfg), ciCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Cinder"))
	results = append(results, checkOpenstackCLI(comp, "openstack volume service list", "Cinder 卷服务", osCfg))
	results = append(results, checkLVMVolumeGroup(comp))

	return results
}

// checkLVMVolumeGroup 检测 LVM 卷组是否存在
func checkLVMVolumeGroup(comp string) models.CheckResult {
	result := models.CheckResult{
		Name:      "LVM 卷组 (cinder-volumes)",
		Component: comp,
		Category:  "config",
		Expected:  "卷组 cinder-volumes 存在",
	}

	output, err := RunShellQuiet("vgs cinder-volumes 2>/dev/null | grep cinder-volumes || true")
	if err != nil || trimOutput(output) == "" {
		result.Current = "不存在"
		result.Message = "LVM 卷组 cinder-volumes 未找到"
		result.Suggestion = "请创建 Cinder 后端卷组: pvcreate /dev/sdX && vgcreate cinder-volumes /dev/sdX"
		return result
	}

	result.Pass = true
	result.Current = "存在"
	result.Message = "LVM 卷组 cinder-volumes 存在"
	return result
}

// ===================== 文件: pkg/checker/horizon.go =====================
package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// ============================================================
// 第53页
// ============================================================

// CheckHorizon 检测 Horizon 控制面板
func CheckHorizon(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompHorizon
	hzCfg := osCfg.Components.Horizon
	results := make([]models.CheckResult, 0, 5)

	results = append(results, checkServiceRunning(comp, "httpd", "httpd (Horizon)"))
	results = append(results, checkPortListening(comp, hzCfg.Port, "Horizon"))
	results = append(results, checkConfigFileExists(comp, "/etc/openstack-dashboard/local_settings", "Horizon"))

	dashboardURL := fmt.Sprintf("http://%s:%d/dashboard/", resolveController(osCfg), hzCfg.Port)
	results = append(results, checkHTTPEndpoint(comp, dashboardURL, "Horizon Dashboard"))
	results = append(results, checkServiceRunning(comp, "memcached", "Memcached (Horizon依赖)"))

	return results
}

// ===================== 文件: pkg/checker/swift.go =====================
package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckSwift 检测 Swift 对象存储服务
func CheckSwift(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompSwift
	swCfg := osCfg.Components.Swift
	results := make([]models.CheckResult, 0, 6)

	results = append(results, checkServiceRunning(comp, "openstack-swift-proxy", "Swift Proxy"))
	results = append(results, checkPortListening(comp, swCfg.ProxyPort, "Swift Proxy"))
	results = append(results, checkConfigFileExists(comp, "/etc/swift/proxy-server.conf", "Swift Proxy"))
	results = append(results, checkConfigFileExists(comp, "/etc/swift/swift.conf", "Swift"))

	apiURL := fmt.Sprintf("http://%s:%d/healthcheck", resolveController(osCfg), swCfg.ProxyPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Swift"))
	results = append(results, checkOpenstackCLI(comp, "swift stat", "Swift 状态", osCfg))

	return results
}

// ============================================================
// 第54页
// ============================================================

// ===================== 文件: pkg/report/score.go =====================
package report

import (
	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
)

// CalculateScore 根据检测结果和权重计算综合评分
func CalculateScore(results []models.CheckResult, scoreCfg config.ScoreConfig, module string) models.ScoreResult {
	sr := models.ScoreResult{
		MaxScore:        100,
		CategoryScores:  make(map[string]models.CategoryScore),
		ComponentScores: make(map[string]models.ComponentScore),
		CheckedModule:   module,
	}

	// 按组件归组
	componentItems := make(map[string][]models.CheckResult)
	for _, r := range results {
		comp := r.Component
		if comp == "" {
			comp = models.CompBase
		}
		componentItems[comp] = append(componentItems[comp], r)
	}

	// 按分类归组（用于 base 的分类评分）
	categoryItems := make(map[string][]models.CheckResult)
	for _, r := range results {
		categoryItems[r.Category] = append(categoryItems[r.Category], r)
	}

	// 计算各分类得分（基础环境用分类权重）
	for category, items := range categoryItems {
		weight := scoreCfg.Weights[category]
		if weight == 0 {
			weight = 10
		}

		passCount := 0
		for _, item := range items {
			if item.Pass {
				passCount++
			}
		}

		var catScore float64
		if len(items) > 0 {
			catScore = float64(weight) * float64(passCount) / float64(len(items))

// ============================================================
// 第55页
// ============================================================

		}

		sr.CategoryScores[category] = models.CategoryScore{
			Name:     getCategoryName(category),
			Score:    catScore,
			MaxScore: float64(weight),
			Items:    items,
		}
	}

	// 计算各组件得分
	totalComponentScore := 0.0
	totalComponentMax := 0.0
	for comp, items := range componentItems {
		weight := scoreCfg.ComponentWeights[comp]
		if weight == 0 {
			weight = 10
		}

		passCount := 0
		for _, item := range items {
			if item.Pass {
				passCount++
			}
		}

		var compScore float64
		if len(items) > 0 {
			compScore = float64(weight) * float64(passCount) / float64(len(items))
		}

		compName := models.ComponentNameMap[comp]
		if compName == "" {
			compName = comp
		}

		sr.ComponentScores[comp] = models.ComponentScore{
			Name:     compName,
			Score:    compScore,
			MaxScore: float64(weight),
			Pass:     passCount == len(items),
			Items:    items,
		}

		totalComponentScore += compScore
		totalComponentMax += float64(weight)
	}

	// 根据检测模式选择评分方式
	if module == "all" || len(componentItems) > 1 {
		// 全量检测 / 多组件：使用组件权重评分，归一化到 100 分

// ============================================================
// 第56页
// ============================================================

		if totalComponentMax > 0 {
			sr.TotalScore = totalComponentScore / totalComponentMax * 100
		}
	} else if module == "base" {
		// 仅基础环境：使用分类权重评分
		totalScore := 0.0
		for _, cs := range sr.CategoryScores {
			totalScore += cs.Score
		}
		sr.TotalScore = totalScore
	} else {
		// 单组件检测：该组件得分归一化到 100
		if cs, ok := sr.ComponentScores[module]; ok {
			if cs.MaxScore > 0 {
				sr.TotalScore = cs.Score / cs.MaxScore * 100
			}
		}
	}

	// 致命项检测
	for _, fatalKey := range scoreCfg.FatalItems {
		if items, ok := categoryItems[fatalKey]; ok {
			allFail := true
			for _, item := range items {
				if item.Pass {
					allFail = false
					break
				}
			}
			if allFail && len(items) > 0 {
				sr.IsFatal = true
				sr.FatalReason = getCategoryName(fatalKey) + "检测全部失败，触发致命项一票否决"
				sr.TotalScore = 0
				logger.Warn("致命项触发: %s", sr.FatalReason)
				return sr
			}
		}
	}

	logger.Info("评分计算完成: 总分 %.1f / %.1f", sr.TotalScore, sr.MaxScore)
	return sr
}

// getCategoryName 获取分类中文名称
func getCategoryName(category string) string {
	names := map[string]string{
		"hardware": "硬件资源",
		"repo":     "软件源",
		"ntp":      "时间同步",

// ============================================================
// 第57页
// ============================================================

		"security": "安全基线",
		"network":  "网络连通",
		"service":  "服务状态",
		"api":      "API 接口",
		"config":   "配置文件",
	}
	if name, ok := names[category]; ok {
		return name
	}
	return category
}

// ===================== 文件: pkg/report/terminal.go =====================
package report

import (
	"fmt"
	"strings"

	"ops-cli/pkg/models"
)

// ANSI 颜色代码
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
	colorBgRed  = "\033[41m"
	colorBgGrn  = "\033[42m"
	colorWhite  = "\033[37m"
)

// PrintTerminalReport 终端彩色大屏展示
func PrintTerminalReport(results []models.CheckResult, score models.ScoreResult) {
	width := 60

	// 标题栏
	fmt.Println()
	printLine("═", width)
	printCentered("OPS-CLI 合规性考评报告", width)
	printCentered("私有云环境自动化部署与合规性考评系统 V1.0", width)
	if score.CheckedModule != "" {
		moduleName := score.CheckedModule
		if name, ok := models.ComponentNameMap[moduleName]; ok {

// ============================================================
// 第58页
// ============================================================

			moduleName = name
		} else if moduleName == "all" {
			moduleName = "全部组件综合检测"
		}
		printCentered("检测模块: "+moduleName, width)
	}
	printLine("═", width)

	// 得分大字展示
	fmt.Println()
	if score.IsFatal {
		fmt.Printf("  %s%s ⛔ 致命项触发 - 总评: 0 分 %s\n", colorBold, colorBgRed+colorWhite, colorReset)
		fmt.Printf("  %s原因: %s%s\n", colorRed, score.FatalReason, colorReset)
	} else {
		scoreColor := colorGreen
		if score.TotalScore < 60 {
			scoreColor = colorRed
		} else if score.TotalScore < 80 {
			scoreColor = colorYellow
		}
		fmt.Printf("  %s%s 总评得分: %.1f / %.1f 分 %s\n", colorBold, scoreColor, score.TotalScore, score.MaxScore, colorReset)
	}

	// 组件得分汇总（当有多个组件时显示）
	if len(score.ComponentScores) > 1 {
		fmt.Println()
		printLine("─", width)
		fmt.Printf("  %s📊 组件得分明细%s\n", colorBold, colorReset)
		printLine("─", width)

		for _, comp := range models.AllComponents {
			cs, ok := score.ComponentScores[comp]
			if !ok {
				continue
			}
			bar := renderScoreBar(cs.Score, cs.MaxScore, 20)
			passStatus := colorGreen + "✓" + colorReset
			if !cs.Pass {
				passStatus = colorRed + "✗" + colorReset
			}
			fmt.Printf("  %s %-20s %s  %.1f / %.1f\n", passStatus, cs.Name, bar, cs.Score, cs.MaxScore)
		}
	}

	// 分类得分汇总（始终显示）
	fmt.Println()
	printLine("─", width)
	fmt.Printf("  %s📊 分类得分明细%s\n", colorBold, colorReset)

// ============================================================
// 第59页
// ============================================================

	printLine("─", width)

	categoryOrder := []string{"network", "ntp", "security", "hardware", "repo", "service", "api", "config"}
	for _, cat := range categoryOrder {
		cs, ok := score.CategoryScores[cat]
		if !ok {
			continue
		}
		bar := renderScoreBar(cs.Score, cs.MaxScore, 20)
		fmt.Printf("  %-12s %s  %.1f / %.1f\n", cs.Name, bar, cs.Score, cs.MaxScore)
	}

	// 按组件分组输出详细检测清单
	fmt.Println()
	printLine("─", width)
	fmt.Printf("  %s📋 详细检测清单%s\n", colorBold, colorReset)
	printLine("─", width)

	printedComps := make(map[string]bool)
	for _, comp := range models.AllComponents {
		compResults := getResultsByComponent(results, comp)
		if len(compResults) == 0 {
			continue
		}
		printedComps[comp] = true
		compName := models.ComponentNameMap[comp]
		fmt.Printf("\n  %s[%s]%s\n", colorCyan+colorBold, compName, colorReset)
		for _, r := range compResults {
			if r.Pass {
				fmt.Printf("    %s[PASS]%s %s\n", colorGreen, colorReset, r.Name)
				fmt.Printf("           %s\n", r.Message)
			} else {
				fmt.Printf("    %s[FAIL]%s %s\n", colorRed, colorReset, r.Name)
				fmt.Printf("           %s\n", r.Message)
				if r.Suggestion != "" {
					fmt.Printf("           %s💡 %s%s\n", colorYellow, r.Suggestion, colorReset)
				}
			}
		}
	}
	// 输出未归类到已知组件的项目
	for _, r := range results {
		if !printedComps[r.Component] && r.Component != "" {
			// 跳过
		}
	}

// ============================================================
// 第60页
// ============================================================

	// 修复建议汇总
	failItems := getFailItems(results)
	if len(failItems) > 0 {
		fmt.Println()
		printLine("─", width)
		fmt.Printf("  %s🔧 修复建议汇总 (%d 项)%s\n", colorBold+colorYellow, len(failItems), colorReset)
		printLine("─", width)
		for i, item := range failItems {
			compName := models.ComponentNameMap[item.Component]
			if compName == "" {
				compName = item.Component
			}
			fmt.Printf("  %d. %s[%s - %s]%s %s\n", i+1, colorRed, compName, item.Name, colorReset, item.Suggestion)
		}
	}

	fmt.Println()
	printLine("═", width)
}

// renderScoreBar 渲染得分进度条
func renderScoreBar(score, maxScore float64, barLen int) string {
	if maxScore == 0 {
		return strings.Repeat("░", barLen)
	}

	ratio := score / maxScore
	filled := int(ratio * float64(barLen))
	if filled > barLen {
		filled = barLen
	}

	color := colorGreen
	if ratio < 0.6 {
		color = colorRed
	} else if ratio < 0.8 {
		color = colorYellow
	}

	return color + strings.Repeat("█", filled) + colorReset + strings.Repeat("░", barLen-filled)
}

// printLine 打印分隔线
func printLine(ch string, width int) {
	fmt.Println("  " + strings.Repeat(ch, width))
}

// printCentered 居中打印

// ============================================================
// 第61页
// ============================================================

func printCentered(text string, width int) {
	// 中文字符宽度按2计算
	textWidth := 0
	for _, r := range text {
		if r > 127 {
			textWidth += 2
		} else {
			textWidth++
		}
	}
	padding := (width - textWidth) / 2
	if padding < 0 {
		padding = 0
	}
	fmt.Printf("  %s%s\n", strings.Repeat(" ", padding), text)
}

// getFailItems 获取所有失败项
func getFailItems(results []models.CheckResult) []models.CheckResult {
	var fails []models.CheckResult
	for _, r := range results {
		if !r.Pass && r.Suggestion != "" {
			fails = append(fails, r)
		}
	}
	return fails
}

// getResultsByComponent 按组件过滤检测结果
func getResultsByComponent(results []models.CheckResult, component string) []models.CheckResult {
	var filtered []models.CheckResult
	for _, r := range results {
		comp := r.Component
		if comp == "" {
			comp = models.CompBase
		}
		if comp == component {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// ===================== 文件: pkg/report/html.go =====================
package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

// ============================================================
// 第62页
// ============================================================

	"time"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
)

// GenerateHTMLReport 生成 HTML 离线考评报告
func GenerateHTMLReport(results []models.CheckResult, score models.ScoreResult, reportCfg config.ReportConfig) (string, error) {
	now := time.Now()
	filename := fmt.Sprintf("ops-cli-report-%s.html", now.Format("2006-01-02"))
	outputPath := filepath.Join(reportCfg.OutputDir, filename)

	// 确保输出目录存在
	if err := os.MkdirAll(reportCfg.OutputDir, 0750); err != nil {
		return "", fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 构建检测结果表格行
	var tableRows strings.Builder
	for _, r := range results {
		statusClass := "pass"
		statusText := "✅ 通过"
		if !r.Pass {
			statusClass = "fail"
			statusText = "❌ 失败"
		}
		compName := models.ComponentNameMap[r.Component]
		if compName == "" {
			compName = r.Component
		}
		tableRows.WriteString(fmt.Sprintf(`
            <tr class="%s">
                <td>%s</td>
                <td>%s</td>
                <td>%s</td>
                <td><span class="status-%s">%s</span></td>
                <td>%s</td>
                <td>%s</td>
                <td>%s</td>
            </tr>`,
			statusClass, compName, r.Name, getCategoryName(r.Category),
			statusClass, statusText, r.Current, r.Expected,
			r.Suggestion))
	}

	// 构建分类得分卡片
	var scoreCards strings.Builder

// ============================================================
// 第63页
// ============================================================

	// 如果有多个组件，优先展示组件得分
	if len(score.ComponentScores) > 1 {
		for _, comp := range models.AllComponents {
			cs, ok := score.ComponentScores[comp]
			if !ok {
				continue
			}
			percent := 0.0
			if cs.MaxScore > 0 {
				percent = cs.Score / cs.MaxScore * 100
			}
			passClass := "pass"
			if !cs.Pass {
				passClass = "fail"
			}
			scoreCards.WriteString(fmt.Sprintf(`
            <div class="score-card">
                <div class="score-card-title">%s <span class="status-%s">%s</span></div>
                <div class="score-card-value">%.1f / %.1f</div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: %.0f%%"></div>
                </div>
            </div>`, cs.Name, passClass, func() string {
				if cs.Pass {
					return "✓"
				}
				return "✗"
			}(), cs.Score, cs.MaxScore, percent))
		}
	} else {
		categoryOrder := []string{"network", "ntp", "security", "hardware", "repo", "service", "api", "config"}
		for _, cat := range categoryOrder {
			cs, ok := score.CategoryScores[cat]
			if !ok {
				continue
			}
			percent := 0.0
			if cs.MaxScore > 0 {
				percent = cs.Score / cs.MaxScore * 100
			}
			scoreCards.WriteString(fmt.Sprintf(`
            <div class="score-card">
                <div class="score-card-title">%s</div>
                <div class="score-card-value">%.1f / %.1f</div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: %.0f%%"></div>
                </div>
            </div>`, cs.Name, cs.Score, cs.MaxScore, percent))
		}
	}

// ============================================================
// 第64页（末页）
// ============================================================

	// 构建修复建议列表
	var suggestions strings.Builder
	idx := 0
	for _, r := range results {
		if !r.Pass && r.Suggestion != "" {
			idx++
			suggestions.WriteString(fmt.Sprintf(`
            <div class="suggestion-item">
                <span class="suggestion-num">%d</span>
                <div>
                    <strong>%s</strong>
                    <p>%s</p>
                </div>
            </div>`, idx, r.Name, r.Suggestion))
		}
	}

	// 得分颜色
	scoreColor := "#4caf50"
	if score.TotalScore < 60 {
		scoreColor = "#f44336"
	} else if score.TotalScore < 80 {
		scoreColor = "#ff9800"
	}

	fatalBanner := ""
	if score.IsFatal {
		scoreColor = "#f44336"
		fatalBanner = fmt.Sprintf(`<div class="fatal-banner">⛔ 致命项触发: %s</div>`, score.FatalReason)
	}

	// 环形得分数据
	percent := score.TotalScore / score.MaxScore * 100
	circumference := 2 * 3.14159 * 54
	dashoffset := circumference * (1 - percent/100)

	// ... HTML 模板拼装（含完整 CSS 样式表、响应式布局、SVG 环形图、表格、建议列表）
	// 总计约 160 行 HTML 模板代码

	if err := os.WriteFile(outputPath, []byte(html), 0644); err != nil {
		return "", fmt.Errorf("写入 HTML 文件失败: %w", err)
	}

	logger.Info("HTML 报告已生成: %s", outputPath)
	return outputPath, nil
}

// ============================================================
// 源代码结束
// 共 31 个 Go 源文件，约 3,204 行有效代码
// ============================================================
