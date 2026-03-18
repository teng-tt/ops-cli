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
