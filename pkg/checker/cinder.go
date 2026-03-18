package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckCinder 检测 Cinder 块存储服务
func CheckCinder(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompCinder
	ciCfg := osCfg.Components.Cinder
	results := make([]models.CheckResult, 0, 8)

	// 1. cinder-api 服务（通常通过 httpd 运行）
	results = append(results, checkServiceRunning(comp, "openstack-cinder-api", "Cinder API"))

	// 2. cinder-scheduler 服务
	results = append(results, checkServiceRunning(comp, "openstack-cinder-scheduler", "Cinder Scheduler"))

	// 3. cinder-volume 服务
	results = append(results, checkServiceRunning(comp, "openstack-cinder-volume", "Cinder Volume"))

	// 4. API 端口监听
	results = append(results, checkPortListening(comp, ciCfg.APIPort, "Cinder"))

	// 5. 数据库
	results = append(results, checkDatabaseExists(comp, ciCfg.DBName, "Cinder"))

	// 6. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/cinder/cinder.conf", "Cinder"))

	// 7. API 接口
	apiURL := fmt.Sprintf("http://%s:%d/v3", resolveController(osCfg), ciCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Cinder"))

	// 8. CLI 验证: 卷服务列表
	results = append(results, checkOpenstackCLI(comp, "openstack volume service list", "Cinder 卷服务", osCfg))

	// 9. 检查 LVM 卷组
	results = append(results, checkLVMVolumeGroup(comp))

	return results
}

// checkLVMVolumeGroup 检测 LVM 卷组是否存在
func checkLVMVolumeGroup(comp string) models.CheckResult {
	result := models.CheckResult{
		Name:      "LVM 卷组 (cinder-volumes)",
		Component: comp,
		Category:  "config",
		Expected:  "卷组 cinder-volumes 存在",
	}

	output, err := RunShellQuiet("vgs cinder-volumes 2>/dev/null | grep cinder-volumes || true")
	if err != nil || trimOutput(output) == "" {
		result.Current = "不存在"
		result.Message = "LVM 卷组 cinder-volumes 未找到"
		result.Suggestion = "请创建 Cinder 后端卷组: pvcreate /dev/sdX && vgcreate cinder-volumes /dev/sdX"
		return result
	}

	result.Pass = true
	result.Current = "存在"
	result.Message = "LVM 卷组 cinder-volumes 存在"
	return result
}
