package checker

import (
	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckKeystone 检测 Keystone 认证服务
// fullMode=true 时（check all），检查所有预期服务注册；
// fullMode=false 时（check keystone），只检查 identity 自身是否注册。
func CheckKeystone(osCfg config.OpenStackConfig, fullMode bool) []models.CheckResult {
	comp := models.CompKeystone
	ksCfg := osCfg.Components.Keystone
	results := make([]models.CheckResult, 0, 10)

	// 1. Apache/httpd 服务状态（Keystone 通过 httpd 运行）
	results = append(results, checkServiceRunning(comp, "httpd", "httpd (Keystone)"))

	// 2. 端口监听
	results = append(results, checkPortListening(comp, ksCfg.Port, "Keystone"))

	// 3. 数据库
	results = append(results, checkDatabaseExists(comp, ksCfg.DBName, "Keystone"))

	// 4. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/keystone/keystone.conf", "Keystone"))

	// 5. API 接口
	results = append(results, checkHTTPEndpoint(comp, osCfg.AuthURL, "Keystone"))

	// 6. CLI 验证: 用户列表
	results = append(results, checkOpenstackCLI(comp, "openstack user list", "Keystone 用户列表", osCfg))

	// 7. CLI 验证: 服务列表
	results = append(results, checkOpenstackCLI(comp, "openstack service list", "Keystone 服务注册", osCfg))

	// 8. 检查 admin-openrc 文件
	results = append(results, checkConfigFileExists(comp, "/root/admin-openrc", "OpenStack 环境脚本"))

	// 9. 服务注册完整性检测
	if fullMode {
		// 全量模式：检查所有预期组件服务是否已注册
		if len(ksCfg.ExpectServices) > 0 {
			results = append(results, checkKeystoneServices(comp, osCfg, ksCfg.ExpectServices))
		}
	} else {
		// 单组件模式：刚装完 Keystone，只检查 identity 自身
		results = append(results, checkKeystoneServices(comp, osCfg, []string{"identity"}))
	}

	return results
}

// checkKeystoneServices 检测 Keystone 中是否注册了预期的服务
func checkKeystoneServices(comp string, osCfg config.OpenStackConfig, expectServices []string) models.CheckResult {
	result := models.CheckResult{
		Name:      "服务注册完整性",
		Component: comp,
		Category:  "api",
		Expected:  "所有预期服务已注册",
	}

	envVars := buildOpenStackEnv(osCfg)
	output, err := RunShellQuiet(envVars + " openstack service list -f value -c Type 2>/dev/null")
	if err != nil {
		result.Message = "无法获取服务列表"
		result.Suggestion = "请检查 Keystone 服务和认证信息"
		return result
	}

	registeredServices := trimOutput(output)
	var missing []string
	for _, svc := range expectServices {
		found := false
		for _, line := range splitLines(registeredServices) {
			if trimOutput(line) == svc {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, svc)
		}
	}

	if len(missing) > 0 {
		result.Current = "缺少: " + joinStrings(missing, ", ")
		result.Message = "部分预期服务未注册"
		result.Suggestion = "以下服务未在 Keystone 注册: " + joinStrings(missing, ", ") + "，请按文档完成服务注册"
	} else {
		result.Pass = true
		result.Current = "全部已注册"
		result.Message = "所有预期服务均已注册"
	}

	return result
}

func splitLines(s string) []string {
	result := make([]string, 0)
	current := ""
	for _, c := range s {
		if c == '\n' {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func joinStrings(ss []string, sep string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
