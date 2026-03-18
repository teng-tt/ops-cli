package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckSwift 检测 Swift 对象存储服务
func CheckSwift(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompSwift
	swCfg := osCfg.Components.Swift
	results := make([]models.CheckResult, 0, 6)

	// 1. swift-proxy-server 服务
	results = append(results, checkServiceRunning(comp, "openstack-swift-proxy", "Swift Proxy"))

	// 2. 端口监听
	results = append(results, checkPortListening(comp, swCfg.ProxyPort, "Swift Proxy"))

	// 3. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/swift/proxy-server.conf", "Swift Proxy"))
	results = append(results, checkConfigFileExists(comp, "/etc/swift/swift.conf", "Swift"))

	// 4. API 接口
	apiURL := fmt.Sprintf("http://%s:%d/healthcheck", resolveController(osCfg), swCfg.ProxyPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Swift"))

	// 5. CLI 验证: 状态查询
	results = append(results, checkOpenstackCLI(comp, "swift stat", "Swift 状态", osCfg))

	return results
}
