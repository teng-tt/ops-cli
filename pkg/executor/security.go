package executor

import (
	"fmt"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureSecurity 配置安全基线（防火墙 + SELinux）
func ConfigureSecurity(secCfg config.SecurityConfig) models.InitResult {
	result := models.InitResult{Name: "安全基线配置"}
	var details []string

	// 步骤1：关闭防火墙
	if secCfg.DisableFirewall {
		logger.Info("关闭 Firewalld 防火墙服务")

		if _, err := utils.RunCommand("systemctl", "stop", "firewalld"); err != nil {
			logger.Warn("停止 firewalld 失败（可能未安装）: %v", err)
			details = append(details, "firewalld 服务未找到或已停止")
		} else {
			details = append(details, "firewalld 已停止")
		}

		if _, err := utils.RunCommand("systemctl", "disable", "firewalld"); err != nil {
			logger.Warn("禁用 firewalld 开机自启失败: %v", err)
		} else {
			details = append(details, "firewalld 开机自启已禁用")
		}
	}

	// 步骤2：关闭 SELinux
	if secCfg.DisableSELinux {
		logger.Info("关闭 SELinux")

		// 动态关闭
		if _, err := utils.RunCommand("setenforce", "0"); err != nil {
			logger.Warn("setenforce 0 执行失败（SELinux 可能已关闭）: %v", err)
			details = append(details, "SELinux 可能已处于关闭状态")
		} else {
			details = append(details, "SELinux 已动态关闭 (setenforce 0)")
		}

		// 永久关闭 - 修改配置文件
		selinuxConfig := "/etc/selinux/config"
		if utils.FileExists(selinuxConfig) {
			if err := utils.BackupFile(selinuxConfig); err != nil {
				logger.Warn("备份 SELinux 配置失败: %v", err)
			}

			// 读取并替换 SELINUX=enforcing 为 SELINUX=disabled
			output, err := utils.RunShell(fmt.Sprintf("sed -i 's/^SELINUX=enforcing/SELINUX=disabled/g; s/^SELINUX=permissive/SELINUX=disabled/g' %s", selinuxConfig))
			if err != nil {
				result.Message = fmt.Sprintf("修改 SELinux 配置文件失败: %v, 输出: %s", err, output)
				return result
			}
			details = append(details, "SELinux 配置文件已设为 disabled（重启生效）")
		} else {
			details = append(details, "未找到 SELinux 配置文件，跳过永久配置")
		}
	}

	result.Success = true
	result.Message = "安全基线配置完成"
	result.Detail = strings.Join(details, "; ")
	return result
}
