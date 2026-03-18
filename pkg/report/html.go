package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ops-cli/pkg/config"
	"ops-cli/pkg/logger"
	"ops-cli/pkg/models"
)

// GenerateHTMLReport 生成 HTML 离线考评报告
func GenerateHTMLReport(results []models.CheckResult, score models.ScoreResult, reportCfg config.ReportConfig) (string, error) {
	now := time.Now()
	filename := fmt.Sprintf("ops-cli-report-%s.html", now.Format("2006-01-02"))
	outputPath := filepath.Join(reportCfg.OutputDir, filename)

	// 确保输出目录存在
	if err := os.MkdirAll(reportCfg.OutputDir, 0750); err != nil {
		return "", fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 构建检测结果表格行
	var tableRows strings.Builder
	for _, r := range results {
		statusClass := "pass"
		statusText := "✅ 通过"
		if !r.Pass {
			statusClass = "fail"
			statusText = "❌ 失败"
		}
		compName := models.ComponentNameMap[r.Component]
		if compName == "" {
			compName = r.Component
		}
		tableRows.WriteString(fmt.Sprintf(`
            <tr class="%s">
                <td>%s</td>
                <td>%s</td>
                <td>%s</td>
                <td><span class="status-%s">%s</span></td>
                <td>%s</td>
                <td>%s</td>
                <td>%s</td>
            </tr>`,
			statusClass, compName, r.Name, getCategoryName(r.Category),
			statusClass, statusText, r.Current, r.Expected,
			r.Suggestion))
	}

	// 构建分类得分卡片
	var scoreCards strings.Builder
	// 如果有多个组件，优先展示组件得分
	if len(score.ComponentScores) > 1 {
		for _, comp := range models.AllComponents {
			cs, ok := score.ComponentScores[comp]
			if !ok {
				continue
			}
			percent := 0.0
			if cs.MaxScore > 0 {
				percent = cs.Score / cs.MaxScore * 100
			}
			passClass := "pass"
			if !cs.Pass {
				passClass = "fail"
			}
			scoreCards.WriteString(fmt.Sprintf(`
            <div class="score-card">
                <div class="score-card-title">%s <span class="status-%s">%s</span></div>
                <div class="score-card-value">%.1f / %.1f</div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: %.0f%%"></div>
                </div>
            </div>`, cs.Name, passClass, func() string {
				if cs.Pass {
					return "✓"
				}
				return "✗"
			}(), cs.Score, cs.MaxScore, percent))
		}
	} else {
		categoryOrder := []string{"network", "ntp", "security", "hardware", "repo", "service", "api", "config"}
		for _, cat := range categoryOrder {
			cs, ok := score.CategoryScores[cat]
			if !ok {
				continue
			}
			percent := 0.0
			if cs.MaxScore > 0 {
				percent = cs.Score / cs.MaxScore * 100
			}
			scoreCards.WriteString(fmt.Sprintf(`
            <div class="score-card">
                <div class="score-card-title">%s</div>
                <div class="score-card-value">%.1f / %.1f</div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: %.0f%%"></div>
                </div>
            </div>`, cs.Name, cs.Score, cs.MaxScore, percent))
		}
	}

	// 构建修复建议列表
	var suggestions strings.Builder
	idx := 0
	for _, r := range results {
		if !r.Pass && r.Suggestion != "" {
			idx++
			suggestions.WriteString(fmt.Sprintf(`
            <div class="suggestion-item">
                <span class="suggestion-num">%d</span>
                <div>
                    <strong>%s</strong>
                    <p>%s</p>
                </div>
            </div>`, idx, r.Name, r.Suggestion))
		}
	}

	// 得分颜色
	scoreColor := "#4caf50"
	if score.TotalScore < 60 {
		scoreColor = "#f44336"
	} else if score.TotalScore < 80 {
		scoreColor = "#ff9800"
	}

	fatalBanner := ""
	if score.IsFatal {
		scoreColor = "#f44336"
		fatalBanner = fmt.Sprintf(`<div class="fatal-banner">⛔ 致命项触发: %s</div>`, score.FatalReason)
	}

	// 环形得分数据
	percent := score.TotalScore / score.MaxScore * 100
	circumference := 2 * 3.14159 * 54 // r=54
	dashoffset := circumference * (1 - percent/100)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>OPS-CLI 合规性考评报告</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: "Microsoft YaHei", "PingFang SC", sans-serif;
            background: #f5f7fa;
            color: #333;
            line-height: 1.6;
        }
        .container { max-width: 1000px; margin: 0 auto; padding: 20px; }
        .header {
            background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
            color: white;
            padding: 30px;
            border-radius: 12px;
            margin-bottom: 20px;
            text-align: center;
        }
        .header h1 { font-size: 24px; margin-bottom: 5px; }
        .header p { opacity: 0.9; font-size: 14px; }
        .info-bar {
            display: flex;
            justify-content: space-between;
            background: white;
            padding: 15px 20px;
            border-radius: 8px;
            margin-bottom: 20px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
            flex-wrap: wrap;
            gap: 10px;
        }
        .info-item { font-size: 14px; color: #666; }
        .info-item strong { color: #333; }
        .score-section {
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 40px;
            background: white;
            padding: 30px;
            border-radius: 12px;
            margin-bottom: 20px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
            flex-wrap: wrap;
        }
        .score-ring { position: relative; width: 140px; height: 140px; }
        .score-ring svg { transform: rotate(-90deg); }
        .score-ring .score-text {
            position: absolute;
            top: 50%%; left: 50%%;
            transform: translate(-50%%, -50%%);
            text-align: center;
        }
        .score-ring .score-number {
            font-size: 36px;
            font-weight: bold;
            color: %s;
        }
        .score-ring .score-label { font-size: 12px; color: #999; }
        .score-cards { display: flex; gap: 15px; flex-wrap: wrap; flex: 1; }
        .score-card {
            flex: 1;
            min-width: 130px;
            background: #fafbfc;
            padding: 12px;
            border-radius: 8px;
            border: 1px solid #eee;
        }
        .score-card-title { font-size: 12px; color: #666; margin-bottom: 4px; }
        .score-card-value { font-size: 18px; font-weight: bold; color: #333; margin-bottom: 6px; }
        .progress-bar {
            height: 6px;
            background: #e0e0e0;
            border-radius: 3px;
            overflow: hidden;
        }
        .progress-fill {
            height: 100%%;
            background: linear-gradient(90deg, #667eea, #764ba2);
            border-radius: 3px;
            transition: width 0.8s ease;
        }
        .fatal-banner {
            background: #f44336;
            color: white;
            padding: 12px 20px;
            border-radius: 8px;
            margin-bottom: 20px;
            font-weight: bold;
            text-align: center;
        }
        .section {
            background: white;
            border-radius: 12px;
            padding: 20px;
            margin-bottom: 20px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
        }
        .section h2 {
            font-size: 18px;
            margin-bottom: 15px;
            padding-bottom: 10px;
            border-bottom: 2px solid #667eea;
        }
        table { width: 100%%; border-collapse: collapse; font-size: 13px; }
        th {
            background: #f5f7fa;
            padding: 10px 8px;
            text-align: left;
            font-weight: 600;
            border-bottom: 2px solid #ddd;
        }
        td { padding: 10px 8px; border-bottom: 1px solid #eee; }
        tr:hover { background: #f9f9ff; }
        .status-pass { color: #4caf50; font-weight: bold; }
        .status-fail { color: #f44336; font-weight: bold; }
        .suggestion-item {
            display: flex;
            gap: 12px;
            padding: 10px 0;
            border-bottom: 1px solid #f0f0f0;
            align-items: flex-start;
        }
        .suggestion-num {
            background: #ff9800;
            color: white;
            width: 24px;
            height: 24px;
            border-radius: 50%%;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 12px;
            font-weight: bold;
            flex-shrink: 0;
        }
        .suggestion-item p { font-size: 13px; color: #666; margin-top: 2px; }
        .footer {
            text-align: center;
            padding: 20px;
            color: #999;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>OPS-CLI 合规性考评报告</h1>
            <p>基于Go语言的私有云环境自动化部署与合规性考评系统 V1.0</p>
        </div>

        <div class="info-bar">
            <div class="info-item">📅 报告时间: <strong>%s</strong></div>
            <div class="info-item">👤 考生姓名: <strong>%s</strong></div>
            <div class="info-item">🆔 考生编号: <strong>%s</strong></div>
            <div class="info-item">🖥️ 设备信息: <strong>%s</strong></div>
        </div>

        %s

        <div class="score-section">
            <div class="score-ring">
                <svg width="140" height="140">
                    <circle cx="70" cy="70" r="54" fill="none" stroke="#e0e0e0" stroke-width="12"/>
                    <circle cx="70" cy="70" r="54" fill="none" stroke="%s" stroke-width="12"
                        stroke-dasharray="%.2f" stroke-dashoffset="%.2f" stroke-linecap="round"/>
                </svg>
                <div class="score-text">
                    <div class="score-number">%.0f</div>
                    <div class="score-label">总分</div>
                </div>
            </div>
            <div class="score-cards">
                %s
            </div>
        </div>

        <div class="section">
            <h2>📋 检测明细</h2>
            <table>
                <thead>
                    <tr>
                        <th>所属组件</th>
                        <th>检测项</th>
                        <th>分类</th>
                        <th>状态</th>
                        <th>当前值</th>
                        <th>期望值</th>
                        <th>修复建议</th>
                    </tr>
                </thead>
                <tbody>
                    %s
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>🔧 修复建议</h2>
            %s
        </div>

        <div class="footer">
            <p>本报告由 OPS-CLI 合规性考评系统自动生成 | 生成时间: %s</p>
        </div>
    </div>
</body>
</html>`,
		scoreColor,
		now.Format("2006-01-02 15:04:05"),
		reportCfg.StudentName,
		reportCfg.StudentID,
		reportCfg.DeviceInfo,
		fatalBanner,
		scoreColor, circumference, dashoffset,
		score.TotalScore,
		scoreCards.String(),
		tableRows.String(),
		suggestions.String(),
		now.Format("2006-01-02 15:04:05"),
	)

	if err := os.WriteFile(outputPath, []byte(html), 0644); err != nil {
		return "", fmt.Errorf("写入 HTML 文件失败: %w", err)
	}

	logger.Info("HTML 报告已生成: %s", outputPath)
	return outputPath, nil
}
