package checker

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
	"ops-cli/pkg/utils"
)

// CheckNetwork 检测域名解析与网络质量
func CheckNetwork(netCfg config.NetworkCheck) []models.CheckResult {
	results := make([]models.CheckResult, 0)

	// 检测1：DNS 解析
	for _, target := range netCfg.DNSTargets {
		results = append(results, checkDNS(target))
	}

	// 检测2：网关连通性（Ping）
	for _, pt := range netCfg.PingTargets {
		results = append(results, checkPing(pt.Gateway))
	}

	if len(results) == 0 {
		results = append(results, models.CheckResult{
			Name:      "网络检测",
			Component: models.CompBase,
			Category:  "network",
			Pass:      true,
			Message:   "未配置网络检测目标，跳过",
		})
	}

	return results
}

// checkDNS 检测域名解析
func checkDNS(domain string) models.CheckResult {
	result := models.CheckResult{
		Name:      fmt.Sprintf("DNS 解析 [%s]", domain),
		Component: models.CompBase,
		Category:  "network",
		Expected:  "可解析到 IP 地址",
	}

	start := time.Now()
	addrs, err := net.LookupHost(domain)
	elapsed := time.Since(start)

	if err != nil {
		result.Message = fmt.Sprintf("域名 %s 解析失败: %v (耗时 %v)", domain, err, elapsed.Round(time.Millisecond))
		result.Suggestion = fmt.Sprintf("请检查 DNS 配置 (/etc/resolv.conf) 和网络连通性，确保能解析 %s", domain)
		logger.Warn("DNS 解析失败: %s - %v", domain, err)
		return result
	}

	result.Pass = true
	result.Current = strings.Join(addrs, ", ")
	result.Message = fmt.Sprintf("域名 %s 解析成功 -> %s (耗时 %v)", domain, strings.Join(addrs, ","), elapsed.Round(time.Millisecond))
	logger.Info("DNS 解析: %s -> %s", domain, strings.Join(addrs, ","))
	return result
}

// checkPing 检测网关连通性与丢包率
func checkPing(gateway string) models.CheckResult {
	result := models.CheckResult{
		Name:      fmt.Sprintf("网关连通性 [%s]", gateway),
		Component: models.CompBase,
		Category:  "network",
		Expected:  "丢包率 0%, 延迟 < 100ms",
	}

	// 发送 4 个 ICMP 包，超时 5 秒
	output, err := utils.RunShell(fmt.Sprintf("ping -c 4 -W 5 %s 2>&1", gateway))
	if err != nil {
		result.Message = fmt.Sprintf("网关 %s 不可达: %v", gateway, err)
		result.Current = "不可达"
		result.Suggestion = fmt.Sprintf("请检查网关 %s 是否正确，网络连线是否正常", gateway)
		logger.Warn("Ping 失败: %s - %v", gateway, err)
		return result
	}

	// 解析丢包率
	lossPercent := parsePingLoss(output)
	avgLatency := parsePingLatency(output)

	result.Current = fmt.Sprintf("丢包率 %s, 平均延迟 %s", lossPercent, avgLatency)

	// 判断丢包率是否可接受（< 10%）
	lossVal, _ := strconv.ParseFloat(strings.TrimSuffix(lossPercent, "%"), 64)
	if lossVal > 10 {
		result.Message = fmt.Sprintf("网关 %s 丢包率过高: %s", gateway, lossPercent)
		result.Suggestion = fmt.Sprintf("丢包率超过 10%%，请检查网络线路质量")
	} else {
		result.Pass = true
		result.Message = fmt.Sprintf("网关 %s 连通正常，丢包率 %s，平均延迟 %s", gateway, lossPercent, avgLatency)
	}

	logger.Info("Ping 检测: %s -> 丢包率=%s 延迟=%s", gateway, lossPercent, avgLatency)
	return result
}

// parsePingLoss 从 ping 输出中提取丢包率
func parsePingLoss(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "packet loss") {
			// 示例: "4 packets transmitted, 4 received, 0% packet loss, time 3003ms"
			parts := strings.Split(line, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if strings.Contains(part, "packet loss") {
					return strings.Fields(part)[0]
				}
			}
		}
	}
	return "N/A"
}

// parsePingLatency 从 ping 输出中提取平均延迟
func parsePingLatency(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "rtt min/avg/max") || strings.Contains(line, "round-trip min/avg/max") {
			// 示例: "rtt min/avg/max/mdev = 0.123/0.456/0.789/0.012 ms"
			parts := strings.Split(line, "=")
			if len(parts) >= 2 {
				values := strings.TrimSpace(parts[1])
				fields := strings.Split(values, "/")
				if len(fields) >= 2 {
					return fields[1] + " ms"
				}
			}
		}
	}
	return "N/A"
}
