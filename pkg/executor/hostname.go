package executor

import (
	"fmt"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureHostname 配置主机名与 /etc/hosts 解析
func ConfigureHostname(hostname string, hosts []config.HostEntry, network config.NetworkConfig) models.InitResult {
	result := models.InitResult{Name: "基础网络与主机名配置"}

	// 步骤1：设置主机名
	logger.Info("设置主机名为: %s", hostname)
	if _, err := utils.RunCommand("hostnamectl", "set-hostname", hostname); err != nil {
		result.Message = fmt.Sprintf("主机名设置失败: %v", err)
		return result
	}

	// 步骤2：配置 /etc/hosts
	logger.Info("配置 /etc/hosts 解析文件")
	if err := utils.BackupFile("/etc/hosts"); err != nil {
		logger.Warn("备份 /etc/hosts 失败: %v", err)
	}

	var hostsContent strings.Builder
	hostsContent.WriteString("# 由 ops-cli 自动生成\n")
	hostsContent.WriteString("127.0.0.1   localhost localhost.localdomain\n")
	hostsContent.WriteString("::1         localhost localhost.localdomain\n")
	for _, h := range hosts {
		hostsContent.WriteString(fmt.Sprintf("%s   %s\n", h.IP, h.Name))
	}

	if err := utils.WriteFile("/etc/hosts", hostsContent.String(), 0644); err != nil {
		result.Message = fmt.Sprintf("/etc/hosts 写入失败: %v", err)
		return result
	}

	// 步骤3：配置网络（如果提供了网络参数）
	if network.IP != "" {
		logger.Info("配置静态网络: IP=%s 网关=%s DNS=%s", network.IP, network.Gateway, network.DNS)

		// 写入 DNS 配置
		dnsContent := fmt.Sprintf("# 由 ops-cli 自动生成\nnameserver %s\n", network.DNS)
		if err := utils.WriteFile("/etc/resolv.conf", dnsContent, 0644); err != nil {
			logger.Warn("DNS 配置写入失败: %v", err)
		}
	}

	result.Success = true
	result.Message = fmt.Sprintf("主机名已设为 [%s]，hosts 解析已更新 %d 条记录", hostname, len(hosts))
	return result
}
