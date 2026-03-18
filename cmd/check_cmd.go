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

// saveCheckResults 将检测结果序列化为 JSON
func saveCheckResults(path string, data *checkResultFile) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}
	return os.WriteFile(path, jsonData, 0644)
}
