package checker

import (
	"fmt"

	"ops-cli/pkg/config"
	"ops-cli/pkg/models"
)

// CheckGlance 检测 Glance 镜像服务
func CheckGlance(osCfg config.OpenStackConfig) []models.CheckResult {
	comp := models.CompGlance
	glCfg := osCfg.Components.Glance
	results := make([]models.CheckResult, 0, 6)

	// 1. glance-api 服务状态
	results = append(results, checkServiceRunning(comp, "openstack-glance-api", "Glance API"))

	// 2. 端口监听
	results = append(results, checkPortListening(comp, glCfg.APIPort, "Glance"))

	// 3. 数据库
	results = append(results, checkDatabaseExists(comp, glCfg.DBName, "Glance"))

	// 4. 配置文件
	results = append(results, checkConfigFileExists(comp, "/etc/glance/glance-api.conf", "Glance"))

	// 5. API 接口
	apiURL := fmt.Sprintf("http://%s:%d", resolveController(osCfg), glCfg.APIPort)
	results = append(results, checkHTTPEndpoint(comp, apiURL, "Glance"))

	// 6. CLI 验证: 镜像列表
	results = append(results, checkOpenstackCLI(comp, "openstack image list", "Glance 镜像列表", osCfg))

	// 7. 镜像存储目录
	results = append(results, checkImageDir(comp, glCfg.ImageDir))

	return results
}

// checkImageDir 检测镜像存储目录
func checkImageDir(comp, imageDir string) models.CheckResult {
	result := models.CheckResult{
		Name:      "镜像存储目录",
		Component: comp,
		Category:  "config",
		Expected:  imageDir + " 存在且可写",
	}

	output, err := RunShellQuiet(fmt.Sprintf("test -d %s && echo 'exists' || echo 'missing'", imageDir))
	if err != nil || trimOutput(output) != "exists" {
		result.Current = "不存在"
		result.Message = fmt.Sprintf("镜像存储目录 %s 不存在", imageDir)
		result.Suggestion = fmt.Sprintf("请创建镜像存储目录: mkdir -p %s && chown glance:glance %s", imageDir, imageDir)
		return result
	}

	result.Pass = true
	result.Current = "存在"
	result.Message = fmt.Sprintf("镜像存储目录 %s 存在", imageDir)
	return result
}

// resolveController 获取 controller 节点地址
func resolveController(osCfg config.OpenStackConfig) string {
	if osCfg.ControllerIP != "" {
		return osCfg.ControllerIP
	}
	return "controller"
}
