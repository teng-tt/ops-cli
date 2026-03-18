package executor

import (
	"fmt"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureKernel 调优操作系统内核参数与资源限制
func ConfigureKernel(kernelCfg config.KernelConfig) models.InitResult {
	result := models.InitResult{Name: "内核参数调优"}
	var details []string

	// 步骤1：配置 sysctl 参数
	if len(kernelCfg.Sysctl) > 0 {
		logger.Info("配置内核 sysctl 参数")

		sysctlFile := "/etc/sysctl.conf"
		if err := utils.BackupFile(sysctlFile); err != nil {
			logger.Warn("备份 sysctl.conf 失败: %v", err)
		}

		// 读取现有内容
		var newContent strings.Builder
		newContent.WriteString("# 由 ops-cli 自动追加的内核参数\n")

		for key, value := range kernelCfg.Sysctl {
			newContent.WriteString(fmt.Sprintf("%s = %s\n", key, value))
			logger.Info("设定内核参数: %s = %s", key, value)
		}

		// 追加到 sysctl.conf
		existingContent := ""
		if utils.FileExists(sysctlFile) {
			data, err := utils.RunShell(fmt.Sprintf("cat %s", sysctlFile))
			if err == nil {
				existingContent = data
			}
		}

		// 合并内容（去除已存在的同 key 行）
		finalContent := mergesSysctl(existingContent, kernelCfg.Sysctl)
		if err := utils.WriteFile(sysctlFile, finalContent, 0644); err != nil {
			result.Message = fmt.Sprintf("sysctl.conf 写入失败: %v", err)
			return result
		}

		// 应用生效
		if output, err := utils.RunCommand("sysctl", "-p"); err != nil {
			logger.Warn("sysctl -p 应用失败: %v", err)
			details = append(details, "sysctl 参数写入成功但应用时存在警告")
		} else {
			details = append(details, fmt.Sprintf("sysctl 参数已应用: %d 项", len(kernelCfg.Sysctl)))
			logger.Debug("sysctl -p 输出:\n%s", output)
		}
	}

	// 步骤2：配置资源限制 (limits.conf)
	if len(kernelCfg.Limits) > 0 {
		logger.Info("配置系统资源限制 (limits.conf)")

		limitsFile := "/etc/security/limits.conf"
		if err := utils.BackupFile(limitsFile); err != nil {
			logger.Warn("备份 limits.conf 失败: %v", err)
		}

		var limitsContent strings.Builder
		// 读取原有内容（排除 ops-cli 生成的部分）
		if utils.FileExists(limitsFile) {
			data, err := utils.RunShell(fmt.Sprintf("grep -v '# ops-cli' %s | grep -v '^# 由 ops-cli' || true", limitsFile))
			if err == nil && data != "" {
				limitsContent.WriteString(data)
				limitsContent.WriteString("\n")
			}
		}

		limitsContent.WriteString("# 由 ops-cli 自动生成的资源限制 # ops-cli\n")
		for _, limit := range kernelCfg.Limits {
			line := fmt.Sprintf("%s\t%s\t%s\t%s # ops-cli", limit.Domain, limit.Type, limit.Item, limit.Value)
			limitsContent.WriteString(line + "\n")
			logger.Info("设定资源限制: %s %s %s %s", limit.Domain, limit.Type, limit.Item, limit.Value)
		}

		if err := utils.WriteFile(limitsFile, limitsContent.String(), 0644); err != nil {
			result.Message = fmt.Sprintf("limits.conf 写入失败: %v", err)
			return result
		}

		details = append(details, fmt.Sprintf("limits.conf 已追加 %d 条限制规则", len(kernelCfg.Limits)))
	}

	result.Success = true
	result.Message = "内核参数与资源限制调优完成"
	result.Detail = strings.Join(details, "; ")
	return result
}

// mergesSysctl 合并 sysctl 配置（同 key 覆盖）
func mergesSysctl(existing string, newParams map[string]string) string {
	lines := strings.Split(existing, "\n")
	existingKeys := make(map[string]bool)

	var result strings.Builder

	// 先写入已有行（跳过将被覆盖的 key）
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			result.WriteString(line + "\n")
			continue
		}
		parts := strings.SplitN(trimmed, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			if _, exists := newParams[key]; exists {
				existingKeys[key] = true
				continue // 跳过旧行，后面会写入新值
			}
		}
		result.WriteString(line + "\n")
	}

	// 追加新参数
	result.WriteString("\n# 由 ops-cli 自动配置的内核参数\n")
	for key, value := range newParams {
		result.WriteString(fmt.Sprintf("%s = %s\n", key, value))
	}

	return result.String()
}
