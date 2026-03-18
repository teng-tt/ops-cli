package executor

import (
	"fmt"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureChrony 安装并配置 Chrony 时间同步服务
func ConfigureChrony(chronyCfg config.ChronyConfig) models.InitResult {
	result := models.InitResult{Name: "时间同步服务编排"}

	// 步骤1：安装 chrony
	logger.Info("安装 chrony 软件包")
	if _, err := utils.RunCommand("yum", "install", "-y", "chrony"); err != nil {
		// 尝试 apt
		if _, err := utils.RunCommand("apt-get", "install", "-y", "chrony"); err != nil {
			result.Message = fmt.Sprintf("chrony 安装失败: %v", err)
			return result
		}
	}

	// 步骤2：备份并写入配置
	chronyConf := "/etc/chrony.conf"
	if utils.FileExists(chronyConf) {
		if err := utils.BackupFile(chronyConf); err != nil {
			logger.Warn("备份 chrony.conf 失败: %v", err)
		}
	}

	var confContent strings.Builder
	confContent.WriteString("# 由 ops-cli 自动生成的 Chrony 配置\n\n")

	// 写入 NTP 上游服务器
	for _, server := range chronyCfg.NTPServers {
		confContent.WriteString(fmt.Sprintf("server %s iburst\n", server))
	}

	confContent.WriteString("\n# 允许同步的子网\n")
	if chronyCfg.AllowSubnet != "" {
		confContent.WriteString(fmt.Sprintf("allow %s\n", chronyCfg.AllowSubnet))
	}

	confContent.WriteString(`
# 本地时钟作为备用源（层级10）
local stratum 10

# 时间漂移记录文件
driftfile /var/lib/chrony/drift

# 启用内核时间同步
rtcsync

# 日志目录
logdir /var/log/chrony
`)

	if err := utils.WriteFile(chronyConf, confContent.String(), 0644); err != nil {
		result.Message = fmt.Sprintf("chrony 配置文件写入失败: %v", err)
		return result
	}

	// 步骤3：重启 chrony 服务并设置开机自启
	logger.Info("重启并启用 chronyd 服务")
	if _, err := utils.RunCommand("systemctl", "restart", "chronyd"); err != nil {
		result.Message = fmt.Sprintf("chronyd 重启失败: %v", err)
		return result
	}

	if _, err := utils.RunCommand("systemctl", "enable", "chronyd"); err != nil {
		logger.Warn("设置 chronyd 开机自启失败: %v", err)
	}

	// 步骤4：验证同步源
	output, err := utils.RunCommand("chronyc", "sources")
	if err != nil {
		logger.Warn("查询 chrony 同步源失败: %v", err)
	} else {
		logger.Info("Chrony 同步源:\n%s", output)
	}

	result.Success = true
	result.Message = fmt.Sprintf("Chrony 已配置 %d 个 NTP 上游服务器并已启动", len(chronyCfg.NTPServers))
	result.Detail = output
	return result
}
