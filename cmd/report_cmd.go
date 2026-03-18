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
