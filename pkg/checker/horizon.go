package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckHorizon 检测 Horizon 控制面板
func CheckHorizon(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompHorizon
	hzCfg := osCfg.Components.Horizon
	results := make([]models.CheckResult, 0, 5)

	// 1. httpd 服务（Horizon 通过 httpd/Apache 运行）
	results = append(results, checkServiceRunning(comp, "httpd", "httpd (Horizon)"))

	// 2. 端口监听
	results = append(results, checkPortListening(comp, hzCfg.Port, "Horizon"))

	// 3. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/openstack-dashboard/local_settings", "Horizon"))

	// 4. HTTP 访问
	dashboardURL := fmt.Sprintf("http://%s:%d/dashboard/", resolveController(osCfg), hzCfg.Port)
	results = append(results, checkHTTPEndpoint(comp, dashboardURL, "Horizon Dashboard"))

	// 5. 检查 memcached 服务（Horizon 依赖）
	results = append(results, checkServiceRunning(comp, "memcached", "Memcached (Horizon依赖)"))

	return results
}
