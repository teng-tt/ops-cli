package checker

import (
	"fmt"
	"os/exec"
	"strings"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// RunShellQuiet 静默执行 shell 命令
func RunShellQuiet(script string) (string, error) {
	cmd := exec.Command("bash", "-c", script)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// trimOutput 去除输出前后空白
func trimOutput(s string) string {
	return strings.TrimSpace(s)
}

// CheckOpenStackComponent 根据组件名路由到对应的检测函数
// fullMode 表示是否为全量检测模式（check all），影响 Keystone 等组件的检测范围
func CheckOpenStackComponent(component string, osCfg config.OpenStackConfig, fullMode bool) []models.CheckResult {
	switch component {
	case models.CompKeystone:
		return CheckKeystone(osCfg, fullMode)
	case models.CompGlance:
		return CheckGlance(osCfg)
	case models.CompPlacement:
		return CheckPlacement(osCfg)
	case models.CompNova:
		return CheckNova(osCfg)
	case models.CompNeutron:
		return CheckNeutron(osCfg)
	case models.CompCinder:
		return CheckCinder(osCfg)
	case models.CompHorizon:
		return CheckHorizon(osCfg)
	case models.CompSwift:
		return CheckSwift(osCfg)
	default:
		return []models.CheckResult{{
			Name:      "未知组件",
			Component: component,
			Category:  "service",
			Message:   "不支持的组件: " + component,
		}}
	}
}

// checkServiceRunning 通用检测：systemd 服务是否运行
func checkServiceRunning(component, serviceName, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 服务状态",
		Component: component,
		Category:  "service",
		Expected:  "active (running)",
	}

	output, err := RunShellQuiet("systemctl is-active " + serviceName + " 2>/dev/null")
	if err != nil || trimOutput(output) != "active" {
		result.Current = trimOutput(output)
		if result.Current == "" {
			result.Current = "未安装或未启动"
		}
		result.Message = displayName + " 服务未运行"
		result.Suggestion = "请执行: systemctl start " + serviceName + " && systemctl enable " + serviceName
		return result
	}

	result.Pass = true
	result.Current = "active (running)"
	result.Message = displayName + " 服务运行正常"
	return result
}

// checkPortListening 通用检测：端口是否监听
func checkPortListening(component string, port int, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 端口监听",
		Component: component,
		Category:  "service",
		Expected:  fmt.Sprintf("端口 %d 已监听", port),
	}

	output, err := RunShellQuiet(fmt.Sprintf("ss -tlnp | grep ':%d ' 2>/dev/null || true", port))
	if err != nil || trimOutput(output) == "" {
		result.Current = fmt.Sprintf("端口 %d 未监听", port)
		result.Message = fmt.Sprintf("%s 端口 %d 未监听", displayName, port)
		result.Suggestion = fmt.Sprintf("请检查 %s 服务是否正确安装和启动，端口 %d 应处于监听状态", displayName, port)
		return result
	}

	result.Pass = true
	result.Current = fmt.Sprintf("端口 %d 已监听", port)
	result.Message = fmt.Sprintf("%s 端口 %d 监听正常", displayName, port)
	return result
}

// checkHTTPEndpoint 通用检测：HTTP 接口可达性
func checkHTTPEndpoint(component, url, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " API 接口",
		Component: component,
		Category:  "api",
		Expected:  "HTTP 可达 (2xx/3xx)",
	}

	output, err := RunShellQuiet(fmt.Sprintf("curl -s -o /dev/null -w '%%{http_code}' --connect-timeout 5 %s 2>/dev/null || echo 000", url))
	statusCode := trimOutput(output)

	if err != nil || statusCode == "" || statusCode == "000" {
		result.Current = "连接失败"
		result.Message = fmt.Sprintf("%s API 不可达: %s", displayName, url)
		result.Suggestion = fmt.Sprintf("请检查 %s 服务是否启动，以及 %s 是否可访问", displayName, url)
		return result
	}

	result.Current = "HTTP " + statusCode
	code := 0
	fmt.Sscanf(statusCode, "%d", &code)
	if code >= 200 && code < 500 {
		result.Pass = true
		result.Message = fmt.Sprintf("%s API 可达 (HTTP %s)", displayName, statusCode)
	} else {
		result.Message = fmt.Sprintf("%s API 返回异常 (HTTP %s)", displayName, statusCode)
		result.Suggestion = fmt.Sprintf("请检查 %s 服务配置和日志", displayName)
	}

	return result
}

// checkDatabaseExists 通用检测：数据库是否存在
func checkDatabaseExists(component, dbName, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 数据库",
		Component: component,
		Category:  "config",
		Expected:  "数据库 " + dbName + " 存在",
	}

	output, err := RunShellQuiet(fmt.Sprintf("mysql -e \"SHOW DATABASES LIKE '%s';\" 2>/dev/null | grep -w %s || true", dbName, dbName))
	if err != nil || trimOutput(output) == "" {
		result.Current = "数据库不存在或 MySQL 不可达"
		result.Message = fmt.Sprintf("%s 数据库 [%s] 未找到", displayName, dbName)
		result.Suggestion = fmt.Sprintf("请创建 %s 数据库: CREATE DATABASE %s;", displayName, dbName)
		return result
	}

	result.Pass = true
	result.Current = "数据库 " + dbName + " 存在"
	result.Message = fmt.Sprintf("%s 数据库 [%s] 存在", displayName, dbName)
	return result
}

// checkConfigFileExists 通用检测：配置文件是否存在
func checkConfigFileExists(component, filePath, displayName string) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " 配置文件",
		Component: component,
		Category:  "config",
		Expected:  filePath + " 存在",
	}

	output, err := RunShellQuiet(fmt.Sprintf("test -f %s && echo 'exists' || echo 'missing'", filePath))
	if err != nil || trimOutput(output) != "exists" {
		result.Current = "不存在"
		result.Message = fmt.Sprintf("%s 配置文件 %s 不存在", displayName, filePath)
		result.Suggestion = fmt.Sprintf("请确认 %s 已正确安装，配置文件 %s 应自动生成", displayName, filePath)
		return result
	}

	result.Pass = true
	result.Current = "存在"
	result.Message = fmt.Sprintf("%s 配置文件 %s 存在", displayName, filePath)
	return result
}

// checkOpenstackCLI 通用检测：OpenStack CLI 命令执行
func checkOpenstackCLI(component, command, displayName string, osCfg config.OpenStackConfig) models.CheckResult {
	result := models.CheckResult{
		Name:      displayName + " CLI 验证",
		Component: component,
		Category:  "api",
		Expected:  "命令执行成功",
	}

	envVars := buildOpenStackEnv(osCfg)
	fullCmd := envVars + " " + command

	output, err := RunShellQuiet(fullCmd + " 2>&1")
	if err != nil {
		result.Current = "执行失败"
		result.Message = fmt.Sprintf("%s CLI 命令执行失败", displayName)
		result.Suggestion = fmt.Sprintf("请检查 OpenStack 客户端是否安装，以及认证信息是否正确。手动测试: source /root/admin-openrc && %s", command)
		return result
	}

	result.Pass = true
	// 截取前100字符避免过长
	if len(output) > 100 {
		output = output[:100] + "..."
	}
	result.Current = trimOutput(output)
	result.Message = fmt.Sprintf("%s CLI 验证通过", displayName)
	return result
}

// buildOpenStackEnv 构建 OpenStack 环境变量
func buildOpenStackEnv(osCfg config.OpenStackConfig) string {
	return fmt.Sprintf(
		"export OS_AUTH_URL=%s OS_USERNAME=%s OS_PASSWORD=%s OS_PROJECT_NAME=%s OS_USER_DOMAIN_NAME=Default OS_PROJECT_DOMAIN_NAME=Default OS_IDENTITY_API_VERSION=3 OS_REGION_NAME=%s;",
		osCfg.AuthURL, osCfg.AdminUser, osCfg.AdminPass, osCfg.AdminProject, osCfg.Region,
	)
}
