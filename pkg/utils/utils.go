package utils

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"ops-cli/pkg/logger"
)

// CheckRoot 校验当前是否以 root 权限运行
func CheckRoot() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("本工具需要 root 权限运行，请使用 sudo 或切换到 root 用户")
	}
	return nil
}

// RunCommand 执行系统命令并返回输出
func RunCommand(name string, args ...string) (string, error) {
	logger.Debug("执行命令: %s %s", name, strings.Join(args, " "))
	start := time.Now()

	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	outStr := strings.TrimSpace(string(output))
	if err != nil {
		logger.Error("命令执行失败 [%s %s] 耗时=%v 错误=%v 输出=%s",
			name, strings.Join(args, " "), elapsed, err, outStr)
		return outStr, fmt.Errorf("命令执行失败: %w\n输出: %s", err, outStr)
	}

	logger.Debug("命令执行成功 [%s] 耗时=%v", name, elapsed)
	return outStr, nil
}

// RunShell 执行 shell 脚本片段
func RunShell(script string) (string, error) {
	return RunCommand("bash", "-c", script)
}

// FileExists 检查文件是否存在
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// BackupFile 备份文件（添加 .bak.日期 后缀）
func BackupFile(path string) error {
	if !FileExists(path) {
		return nil
	}

	backupPath := fmt.Sprintf("%s.bak.%s", path, time.Now().Format("20060102150405"))
	logger.Info("备份文件: %s -> %s", path, backupPath)

	input, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取源文件失败: %w", err)
	}

	if err := os.WriteFile(backupPath, input, 0644); err != nil {
		return fmt.Errorf("写入备份文件失败: %w", err)
	}

	return nil
}

// WriteFile 安全写入文件内容
func WriteFile(path string, content string, perm os.FileMode) error {
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		return fmt.Errorf("写入文件 %s 失败: %w", path, err)
	}
	logger.Info("文件写入成功: %s", path)
	return nil
}

// MaskSensitive 脱敏处理（保留前后各2字符，中间用 **** 替代）
func MaskSensitive(s string) string {
	if len(s) <= 4 {
		return "****"
	}
	return s[:2] + "****" + s[len(s)-2:]
}

// PrintBanner 输出系统横幅
func PrintBanner() {
	banner := `
 ██████╗ ██████╗ ███████╗     ██████╗██╗     ██╗
██╔═══██╗██╔══██╗██╔════╝    ██╔════╝██║     ██║
██║   ██║██████╔╝███████╗    ██║     ██║     ██║
██║   ██║██╔═══╝ ╚════██║    ██║     ██║     ██║
╚██████╔╝██║     ███████║    ╚██████╗███████╗██║
 ╚═════╝ ╚═╝     ╚══════╝     ╚═════╝╚══════╝╚═╝
  基于Go语言的私有云环境自动化部署与合规性考评系统 V1.0
`
	fmt.Println(banner)
}
