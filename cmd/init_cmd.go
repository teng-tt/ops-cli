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
