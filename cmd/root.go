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
