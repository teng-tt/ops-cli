package executor

import (
	"fmt"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// ConfigureYumRepo 替换和配置 Yum/Apt 软件源
func ConfigureYumRepo(yumCfg config.YumConfig) models.InitResult {
	result := models.InitResult{Name: "软件源替换"}

	repoDir := "/etc/yum.repos.d"

	// 步骤1：判断系统类型
	if !utils.FileExists(repoDir) {
		// 尝试 apt 源
		repoDir = "/etc/apt"
		if !utils.FileExists(repoDir) {
			result.Message = "未找到 yum 或 apt 软件源目录"
			return result
		}
		return configureAptRepo(yumCfg)
	}

	// 步骤2：备份原有 repo 文件
	if yumCfg.Backup {
		logger.Info("备份原有 Yum 源文件")
		if _, err := utils.RunShell("mkdir -p /etc/yum.repos.d/backup && mv /etc/yum.repos.d/*.repo /etc/yum.repos.d/backup/ 2>/dev/null; true"); err != nil {
			logger.Warn("备份源文件时出现警告: %v", err)
		}
	}

	// 步骤3：写入新的 repo 文件
	for _, repo := range yumCfg.Repos {
		logger.Info("写入软件源: %s -> %s", repo.Name, repo.BaseURL)

		enabled := 0
		if repo.Enabled {
			enabled = 1
		}
		gpgcheck := 0
		if repo.GPGCheck {
			gpgcheck = 1
		}

		repoContent := fmt.Sprintf(`[%s]
name=%s
baseurl=%s
enabled=%d
gpgcheck=%d
`, repo.Name, repo.Name, repo.BaseURL, enabled, gpgcheck)

		repoPath := fmt.Sprintf("/etc/yum.repos.d/%s.repo", repo.Name)
		if err := utils.WriteFile(repoPath, repoContent, 0644); err != nil {
			result.Message = fmt.Sprintf("写入源文件 %s 失败: %v", repoPath, err)
			return result
		}
	}

	// 步骤4：清理并重建缓存
	logger.Info("清理 Yum 缓存并重建")
	if _, err := utils.RunCommand("yum", "clean", "all"); err != nil {
		logger.Warn("yum clean all 执行警告: %v", err)
	}

	if _, err := utils.RunCommand("yum", "makecache"); err != nil {
		result.Message = fmt.Sprintf("yum makecache 失败: %v", err)
		return result
	}

	result.Success = true
	result.Message = fmt.Sprintf("已配置 %d 个 Yum 软件源，缓存重建完成", len(yumCfg.Repos))
	return result
}

// configureAptRepo 配置 Apt 源（Debian/Ubuntu 系统）
func configureAptRepo(yumCfg config.YumConfig) models.InitResult {
	result := models.InitResult{Name: "软件源替换(Apt)"}

	if yumCfg.Backup {
		if err := utils.BackupFile("/etc/apt/sources.list"); err != nil {
			logger.Warn("备份 sources.list 失败: %v", err)
		}
	}

	var sourcesContent strings.Builder
	sourcesContent.WriteString("# 由 ops-cli 自动生成\n")
	for _, repo := range yumCfg.Repos {
		sourcesContent.WriteString(fmt.Sprintf("deb %s\n", repo.BaseURL))
	}

	if err := utils.WriteFile("/etc/apt/sources.list", sourcesContent.String(), 0644); err != nil {
		result.Message = fmt.Sprintf("写入 sources.list 失败: %v", err)
		return result
	}

	if _, err := utils.RunCommand("apt-get", "update"); err != nil {
		result.Message = fmt.Sprintf("apt-get update 失败: %v", err)
		return result
	}

	result.Success = true
	result.Message = fmt.Sprintf("已配置 %d 个 Apt 软件源", len(yumCfg.Repos))
	return result
}
