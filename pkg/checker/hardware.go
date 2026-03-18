package checker

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// CheckHardware 检测硬件资源是否满足最低要求
func CheckHardware(hwCfg config.HardwareCheck) []models.CheckResult {
	results := make([]models.CheckResult, 0, 3)

	// 检测1：CPU 核数
	results = append(results, checkCPU(hwCfg.MinCPU))

	// 检测2：内存容量
	results = append(results, checkMemory(hwCfg.MinMemoryGB))

	// 检测3：磁盘剩余空间
	results = append(results, checkDisk(hwCfg.MinDiskGB))

	return results
}

// checkCPU 检测 CPU 核数
func checkCPU(minCPU int) models.CheckResult {
	result := models.CheckResult{
		Name:      "CPU 核数检测",
		Component: models.CompBase,
		Category:  "hardware",
		Expected:  fmt.Sprintf(">= %d 核", minCPU),
	}

	cpuCount := runtime.NumCPU()
	result.Current = fmt.Sprintf("%d 核", cpuCount)

	if cpuCount >= minCPU {
		result.Pass = true
		result.Message = fmt.Sprintf("CPU 核数 %d 满足最低要求 %d", cpuCount, minCPU)
	} else {
		result.Message = fmt.Sprintf("CPU 核数 %d 不满足最低要求 %d", cpuCount, minCPU)
		result.Suggestion = fmt.Sprintf("当前 CPU 核数不足，OpenStack 建议至少 %d 核，请升级硬件配置", minCPU)
	}

	logger.Info("CPU 检测: %s", result.Message)
	return result
}

// checkMemory 检测内存容量
func checkMemory(minMemGB int) models.CheckResult {
	result := models.CheckResult{
		Name:      "内存容量检测",
		Component: models.CompBase,
		Category:  "hardware",
		Expected:  fmt.Sprintf(">= %d GB", minMemGB),
	}

	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		result.Message = fmt.Sprintf("读取 /proc/meminfo 失败: %v", err)
		result.Suggestion = "请检查系统是否为 Linux 环境"
		return result
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				memKB, _ := strconv.ParseInt(fields[1], 10, 64)
				memGB := float64(memKB) / 1024 / 1024
				result.Current = fmt.Sprintf("%.1f GB", memGB)

				if memGB >= float64(minMemGB) {
					result.Pass = true
					result.Message = fmt.Sprintf("内存 %.1f GB 满足最低要求 %d GB", memGB, minMemGB)
				} else {
					result.Message = fmt.Sprintf("内存 %.1f GB 不满足最低要求 %d GB", memGB, minMemGB)
					result.Suggestion = fmt.Sprintf("当前内存不足，建议至少 %d GB，请增加物理内存或调整虚拟机配置", minMemGB)
				}
				break
			}
		}
	}

	if result.Current == "" {
		result.Message = "无法解析内存信息"
		result.Suggestion = "请检查 /proc/meminfo 文件是否正常"
	}

	logger.Info("内存检测: %s", result.Message)
	return result
}

// checkDisk 检测磁盘剩余空间（根分区）
func checkDisk(minDiskGB int) models.CheckResult {
	result := models.CheckResult{
		Name:      "磁盘空间检测",
		Component: models.CompBase,
		Category:  "hardware",
		Expected:  fmt.Sprintf(">= %d GB (根分区可用)", minDiskGB),
	}

	output, err := utils.RunShell("df -BG / | tail -1 | awk '{print $4}'")
	if err != nil {
		result.Message = fmt.Sprintf("获取磁盘信息失败: %v", err)
		result.Suggestion = "请确认 df 命令可正常执行"
		return result
	}

	// 解析剩余空间（去掉 G 后缀）
	availStr := strings.TrimSuffix(strings.TrimSpace(output), "G")
	availGB, err := strconv.ParseInt(availStr, 10, 64)
	if err != nil {
		result.Message = fmt.Sprintf("解析磁盘空间失败: %v (原始值: %s)", err, output)
		return result
	}

	result.Current = fmt.Sprintf("%d GB 可用", availGB)

	if availGB >= int64(minDiskGB) {
		result.Pass = true
		result.Message = fmt.Sprintf("磁盘可用 %d GB 满足最低要求 %d GB", availGB, minDiskGB)
	} else {
		result.Message = fmt.Sprintf("磁盘可用 %d GB 不满足最低要求 %d GB", availGB, minDiskGB)
		result.Suggestion = fmt.Sprintf("当前磁盘空间不足，建议至少 %d GB 可用，请清理磁盘或扩容", minDiskGB)
	}

	logger.Info("磁盘检测: %s", result.Message)
	return result
}
