package checker

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// CheckTimeDrift 检测系统时间与 NTP 上游的漂移精度
func CheckTimeDrift(ntpCfg config.NTPCheck) []models.CheckResult {
	results := make([]models.CheckResult, 0, 2)

	// 检测1：chrony 服务状态
	serviceResult := checkChronyService()
	results = append(results, serviceResult)

	// 检测2：时间偏移量
	offsetResult := checkTimeOffset(ntpCfg.MaxOffsetMs)
	results = append(results, offsetResult)

	return results
}

// checkChronyService 检测 chronyd 服务运行状态
func checkChronyService() models.CheckResult {
	result := models.CheckResult{
		Name:      "Chrony 服务状态",
		Component: models.CompBase,
		Category:  "ntp",
		Expected:  "active (running)",
	}

	output, err := utils.RunShell("systemctl is-active chronyd 2>/dev/null")
	if err != nil || strings.TrimSpace(output) != "active" {
		result.Current = strings.TrimSpace(output)
		if result.Current == "" {
			result.Current = "未安装或无法检测"
		}
		result.Message = "chronyd 服务未运行"
		result.Suggestion = "请执行 ops-cli init 安装并启动 chrony，或手动执行: systemctl start chronyd"
		logger.Warn("chronyd 服务未运行: %s", output)
		return result
	}

	result.Pass = true
	result.Current = "active (running)"
	result.Message = "chronyd 服务运行正常"
	logger.Info("chronyd 服务状态: 正常运行")
	return result
}

// checkTimeOffset 解析 chronyc tracking 输出，判断时间偏移
func checkTimeOffset(maxOffsetMs float64) models.CheckResult {
	result := models.CheckResult{
		Name:      "时间漂移检测",
		Component: models.CompBase,
		Category:  "ntp",
		Expected:  fmt.Sprintf("< %.1f ms", maxOffsetMs),
	}

	output, err := utils.RunCommand("chronyc", "tracking")
	if err != nil {
		result.Message = fmt.Sprintf("chronyc tracking 执行失败: %v", err)
		result.Suggestion = "请确认 chrony 已安装并运行: systemctl status chronyd"
		return result
	}

	// 解析 System time 偏移量
	// 示例行: "System time     : 0.000001234 seconds slow of NTP time"
	var offsetMs float64
	found := false

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "System time") {
			parts := strings.Fields(line)
			for i, p := range parts {
				if p == ":" && i+1 < len(parts) {
					val, err := strconv.ParseFloat(parts[i+1], 64)
					if err == nil {
						offsetMs = math.Abs(val) * 1000 // 秒转毫秒
						found = true
					}
					break
				}
			}
			break
		}
	}

	if !found {
		// 尝试解析 Last offset 行
		for _, line := range lines {
			if strings.Contains(line, "Last offset") {
				parts := strings.Fields(line)
				for i, p := range parts {
					if p == ":" && i+1 < len(parts) {
						valStr := strings.TrimRight(parts[i+1], "+-")
						val, err := strconv.ParseFloat(valStr, 64)
						if err == nil {
							offsetMs = math.Abs(val) * 1000
							found = true
						}
						break
					}
				}
				break
			}
		}
	}

	if !found {
		result.Message = "无法解析时间偏移量"
		result.Suggestion = "请检查 chronyc tracking 输出是否正常"
		return result
	}

	result.Current = fmt.Sprintf("%.4f ms", offsetMs)

	if offsetMs < maxOffsetMs {
		result.Pass = true
		result.Message = fmt.Sprintf("时间偏移 %.4f ms，在可接受范围内 (< %.1f ms)", offsetMs, maxOffsetMs)
	} else {
		result.Message = fmt.Sprintf("时间偏移 %.4f ms，超出阈值 %.1f ms", offsetMs, maxOffsetMs)
		result.Suggestion = fmt.Sprintf("系统时间偏差过大，请检查 NTP 上游服务器是否可达，或执行 chronyc makestep 强制同步")
	}

	logger.Info("时间漂移检测: %s", result.Message)
	return result
}
