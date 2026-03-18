package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckNeutron 检测 Neutron 网络服务
func CheckNeutron(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompNeutron
	ntCfg := osCfg.Components.Neutron
	results := make([]models.CheckResult, 0, 10)

	// 1. neutron-server 服务
	results = append(results, checkServiceRunning(comp, "neutron-server", "Neutron Server"))

	// 2. neutron-linuxbridge-agent 或 neutron-openvswitch-agent
	agentService := "neutron-linuxbridge-agent"
	agentName := "Neutron LinuxBridge Agent"
	if ntCfg.NetworkType == "openvswitch" || ntCfg.NetworkType == "ovs" {
		agentService = "neutron-openvswitch-agent"
		agentName = "Neutron OVS Agent"
	}
	results = append(results, checkServiceRunning(comp, agentService, agentName))

	// 3. neutron-dhcp-agent
	results = append(results, checkServiceRunning(comp, "neutron-dhcp-agent", "Neutron DHCP Agent"))

	// 4. neutron-metadata-agent
	results = append(results, checkServiceRunning(comp, "neutron-metadata-agent", "Neutron Metadata Agent"))

	// 5. neutron-l3-agent（如果使用自服务网络）
	results = append(results, checkServiceRunning(comp, "neutron-l3-agent", "Neutron L3 Agent"))

	// 6. API 端口监听
	results = append(results, checkPortListening(comp, ntCfg.APIPort, "Neutron"))

	// 7. 数据库
	results = append(results, checkDatabaseExists(comp, ntCfg.DBName, "Neutron"))

	// 8. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/neutron/neutron.conf", "Neutron"))
	results = append(results, checkConfigFileExists(comp, "/etc/neutron/plugins/ml2/ml2_conf.ini", "Neutron ML2 插件"))

	// 9. API 接口
	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), ntCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Neutron"))

	// 10. CLI 验证: 网络代理列表
	results = append(results, checkOpenstackCLI(comp, "openstack network agent list", "Neutron 网络代理", osCfg))

	// 11. CLI 验证: 网络列表
	results = append(results, checkOpenstackCLI(comp, "openstack network list", "Neutron 网络列表", osCfg))

	return results
}
