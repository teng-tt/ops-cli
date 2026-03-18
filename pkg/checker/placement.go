package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckPlacement 检测 Placement 资源追踪服务
func CheckPlacement(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompPlacement
	plCfg := osCfg.Components.Placement
	results := make([]models.CheckResult, 0, 5)

	// 1. httpd 服务（Placement 通常通过 httpd 运行）
	results = append(results, checkServiceRunning(comp, "httpd", "httpd (Placement)"))

	// 2. 端口监听
	results = append(results, checkPortListening(comp, plCfg.Port, "Placement"))

	// 3. 数据库
	results = append(results, checkDatabaseExists(comp, plCfg.DBName, "Placement"))

	// 4. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/placement/placement.conf", "Placement"))

	// 5. API 接口
	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), plCfg.Port)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Placement"))

	return results
}
