package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckNova 检测 Nova 计算服务
func CheckNova(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompNova
	novaCfg := osCfg.Components.Nova
	results := make([]models.CheckResult, 0, 10)

	// 1. nova-api 服务
	results = append(results, checkServiceRunning(comp, "openstack-nova-api", "Nova API"))

	// 2. nova-scheduler 服务
	results = append(results, checkServiceRunning(comp, "openstack-nova-scheduler", "Nova Scheduler"))

	// 3. nova-conductor 服务
	results = append(results, checkServiceRunning(comp, "openstack-nova-conductor", "Nova Conductor"))

	// 4. nova-novncproxy 服务
	results = append(results, checkServiceRunning(comp, "openstack-nova-novncproxy", "Nova VNC Proxy"))

	// 5. API 端口监听
	results = append(results, checkPortListening(comp, novaCfg.APIPort, "Nova API"))

	// 6. VNC 端口监听
	results = append(results, checkPortListening(comp, novaCfg.VNCPort, "Nova VNC"))

	// 7. 数据库
	results = append(results, checkDatabaseExists(comp, novaCfg.DBName, "Nova"))
	results = append(results, checkDatabaseExists(comp, novaCfg.DBName+"_api", "Nova API"))
	results = append(results, checkDatabaseExists(comp, novaCfg.DBName+"_cell0", "Nova Cell0"))

	// 8. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/nova/nova.conf", "Nova"))

	// 9. API 接口
	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), novaCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Nova"))

	// 10. CLI 验证: 计算服务列表
	results = append(results, checkOpenstackCLI(comp, "openstack compute service list", "Nova 计算服务列表", osCfg))

	// 11. CLI 验证: hypervisor 列表
	results = append(results, checkOpenstackCLI(comp, "openstack hypervisor list", "Nova Hypervisor", osCfg))

	// 12. nova-compute 服务（计算节点）
	results = append(results, checkNovaCompute(comp, osCfg))

	return results
}

// checkNovaCompute 检测 nova-compute 服务和计算节点注册
func checkNovaCompute(comp string, osCfg config.OpenStackConfig) models.CheckResult {
	result := models.CheckResult{
		Name:      "计算节点注册",
		Component: comp,
		Category:  "service",
		Expected:  "至少 1 个计算节点已注册",
	}

	envVars := buildOpenStackEnv(osCfg)
	output, err := RunShellQuiet(envVars + " openstack hypervisor list -f value -c 'Hypervisor Hostname' 2>/dev/null")
	if err != nil || trimOutput(output) == "" {
		result.Current = "无计算节点"
		result.Message = "未检测到已注册的计算节点"
		result.Suggestion = "请确保计算节点已安装并启动 nova-compute 服务，然后在控制节点执行: su -s /bin/sh -c 'nova-manage cell_v2 discover_hosts --verbose' nova"
		return result
	}

	lines := splitLines(trimOutput(output))
	count := 0
	for _, l := range lines {
		if trimOutput(l) != "" {
			count++
		}
	}

	result.Pass = count > 0
	result.Current = fmt.Sprintf("%d 个计算节点", count)
	if result.Pass {
		result.Message = fmt.Sprintf("已注册 %d 个计算节点", count)
	} else {
		result.Message = "未检测到计算节点"
	}

	return result
}
