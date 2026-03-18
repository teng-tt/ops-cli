package checker

import (
	"fmt"
	"net/http"
	"time"

	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
)

// CheckRepoConnectivity 检测软件源连通性
func CheckRepoConnectivity(repoURLs []string) []models.CheckResult {
	results := make([]models.CheckResult, 0, len(repoURLs))

	if len(repoURLs) == 0 {
		results = append(results, models.CheckResult{
			Name:      "软件源连通性",
			Component: models.CompBase,
			Category:  "repo",
			Pass:      true,
			Message:   "未配置需检测的软件源地址，跳过",
		})
		return results
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for _, url := range repoURLs {
		result := models.CheckResult{
			Name:      fmt.Sprintf("软件源 [%s]", url),
			Component: models.CompBase,
			Category:  "repo",
			Expected:  "HTTP 200 OK",
		}

		start := time.Now()
		resp, err := client.Get(url)
		elapsed := time.Since(start)

		if err != nil {
			result.Message = fmt.Sprintf("源不可达: %v (耗时 %v)", err, elapsed.Round(time.Millisecond))
			result.Current = "连接失败"
			result.Suggestion = fmt.Sprintf("请检查源地址 %s 是否正确，网络是否连通", url)
			logger.Warn("源不可达: %s - %v", url, err)
		} else {
			resp.Body.Close()
			result.Current = fmt.Sprintf("HTTP %d (耗时 %v)", resp.StatusCode, elapsed.Round(time.Millisecond))

			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				result.Pass = true
				result.Message = fmt.Sprintf("源可达 HTTP %d, 耗时 %v", resp.StatusCode, elapsed.Round(time.Millisecond))
			} else {
				result.Message = fmt.Sprintf("源返回异常状态码 HTTP %d", resp.StatusCode)
				result.Suggestion = fmt.Sprintf("源 %s 返回 HTTP %d，请检查源地址是否有效", url, resp.StatusCode)
			}
			logger.Info("源检测: %s -> HTTP %d (%v)", url, resp.StatusCode, elapsed.Round(time.Millisecond))
		}

		results = append(results, result)
	}

	return results
}
