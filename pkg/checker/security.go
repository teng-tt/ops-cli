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
