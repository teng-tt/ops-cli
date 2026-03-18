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
