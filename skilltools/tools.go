// Package skilltools provides each sales-analysis skill as a standalone Eino InvokableTool.
// This is the "Tool version" — all 7 skills are exposed directly as function-calling tools,
// so the LLM can invoke them without the progressive-disclosure Skill Middleware.
package skilltools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// runScript executes a Python script at the given absolute path with the provided CLI args.
func runScript(scriptPath string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmdArgs := append([]string{scriptPath}, args...)
	cmd := exec.CommandContext(ctx, "python3", cmdArgs...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	errOut := strings.TrimSpace(stderr.String())

	if err != nil {
		return fmt.Sprintf("STDERR: %s\nERROR: %v", errOut, err), nil
	}
	if errOut != "" {
		return fmt.Sprintf("%s\nSTDERR: %s", out, errOut), nil
	}
	return out, nil
}

// ── 1. fetch_data ─────────────────────────────────────────────────────────────

type FetchDataParams struct {
	Start string `json:"start" jsonschema:"description=Start date in YYYY-MM-DD format. Q1:2024-01-01 Q2:2024-04-01 Q3:2024-07-01 Q4:2024-10-01 H1:2024-01-01 full-year:2024-01-01,example=2024-10-01"`
	End   string `json:"end"   jsonschema:"description=End date in YYYY-MM-DD format. Q1:2024-03-31 Q2:2024-06-30 Q3:2024-09-30 Q4:2024-12-31 H1:2024-06-30 full-year:2024-12-31,example=2024-12-31"`
}

func newFetchDataTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "fetch_data", "scripts", "fetch.py")
	return utils.InferTool(
		"fetch_data",
		"从 SQLite 数据库中提取指定时间段的原始销售数据，保存到 tmp/raw_sales.json。这是 Pipeline 的第一步，必须最先执行。",
		func(_ context.Context, p *FetchDataParams) (string, error) {
			args := []string{}
			if p.Start != "" {
				args = append(args, "--start", p.Start)
			}
			if p.End != "" {
				args = append(args, "--end", p.End)
			}
			return runScript(script, args...)
		},
	)
}

// ── 2. filter_data ────────────────────────────────────────────────────────────

type FilterDataParams struct {
	Region    string  `json:"region,omitempty"     jsonschema:"description=按区域过滤，例如：华东区、华南区、华北区、西南区。留空则不过滤区域。"`
	Category  string  `json:"category,omitempty"   jsonschema:"description=按产品类目过滤（可选）。"`
	MinAmount float64 `json:"min_amount,omitempty" jsonschema:"description=最小订单金额过滤（可选，默认 0）。"`
}

func newFilterDataTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "filter_data", "scripts", "filter.py")
	return utils.InferTool(
		"filter_data",
		"对 fetch_data 提取的原始数据按区域、类目、金额进行过滤，输出 tmp/filtered_sales.json。必须在 fetch_data 之后执行。",
		func(_ context.Context, p *FilterDataParams) (string, error) {
			args := []string{}
			if p.Region != "" {
				args = append(args, "--region", p.Region)
			}
			if p.Category != "" {
				args = append(args, "--category", p.Category)
			}
			if p.MinAmount > 0 {
				args = append(args, "--min-amount", fmt.Sprintf("%.2f", p.MinAmount))
			}
			return runScript(script, args...)
		},
	)
}

// ── 3. compute_kpi ────────────────────────────────────────────────────────────

type ComputeKPIParams struct {
	TopN int `json:"top_n,omitempty" jsonschema:"description=排名前 N 的产品数量，默认为 10。如果用户说 Top 5 则填 5。,default=10"`
}

func newComputeKPITool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "compute_kpi", "scripts", "compute.py")
	return utils.InferTool(
		"compute_kpi",
		"计算销售 KPI：Top N 产品排名、总销售额、平均订单额、月度增长率，输出 tmp/kpi.json。在 filter_data 之后执行，用户需要统计/排名时使用。",
		func(_ context.Context, p *ComputeKPIParams) (string, error) {
			args := []string{}
			if p.TopN > 0 {
				args = append(args, "--top-n", fmt.Sprintf("%d", p.TopN))
			}
			return runScript(script, args...)
		},
	)
}

// ── 4. detect_anomaly ─────────────────────────────────────────────────────────

type DetectAnomalyParams struct {
	Sigma float64 `json:"sigma,omitempty" jsonschema:"description=异常检测的标准差阈值，默认 3.0。超过 sigma 倍标准差的订单视为异常。,default=3.0"`
}

func newDetectAnomalyTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "detect_anomaly", "scripts", "detect.py")
	return utils.InferTool(
		"detect_anomaly",
		"使用 3σ 方法检测异常订单，输出 tmp/anomalies.json。在 filter_data 之后执行，用户提到\"异常\"、\"检查\"时使用。",
		func(_ context.Context, p *DetectAnomalyParams) (string, error) {
			args := []string{}
			if p.Sigma > 0 {
				args = append(args, "--sigma", fmt.Sprintf("%.1f", p.Sigma))
			}
			return runScript(script, args...)
		},
	)
}

// ── 5. export_excel ───────────────────────────────────────────────────────────

type ExportExcelParams struct {
	Output string `json:"output,omitempty" jsonschema:"description=输出文件名（不含路径），例如 sales_report_2024Q4_华东.xlsx。默认为 sales_report.xlsx。"`
}

func newExportExcelTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "export_excel", "scripts", "export.py")
	return utils.InferTool(
		"export_excel",
		"将 KPI 和异常数据导出为多 Sheet 的 Excel 报告，保存到 output/ 目录。在 compute_kpi 之后执行，用户要求\"导出\"/\"保存\"/\"Excel\"时使用。",
		func(_ context.Context, p *ExportExcelParams) (string, error) {
			args := []string{}
			if p.Output != "" {
				args = append(args, "--output", p.Output)
			}
			return runScript(script, args...)
		},
	)
}

// ── 6. write_summary ──────────────────────────────────────────────────────────

type WriteSummaryParams struct {
	Lang string `json:"lang,omitempty" jsonschema:"description=摘要语言：zh（中文，默认）或 en（英文）。,enum=zh,enum=en,default=zh"`
}

func newWriteSummaryTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "write_summary", "scripts", "summarize.py")
	return utils.InferTool(
		"write_summary",
		"根据 KPI 和异常数据生成文字分析摘要，保存到 output/summary.txt。在 export_excel 之后或用户需要摘要时执行。",
		func(_ context.Context, p *WriteSummaryParams) (string, error) {
			args := []string{}
			if p.Lang != "" {
				args = append(args, "--lang", p.Lang)
			}
			return runScript(script, args...)
		},
	)
}

// ── 7. send_email ─────────────────────────────────────────────────────────────

type SendEmailParams struct {
	To      string `json:"to"               jsonschema:"required,description=收件人邮箱地址，从用户指令中提取。"`
	Subject string `json:"subject,omitempty" jsonschema:"description=邮件主题，默认为"销售分析报告 Sales Analysis Report"。"`
}

func newSendEmailTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "send_email", "scripts", "send.py")
	return utils.InferTool(
		"send_email",
		"将 output/summary.txt 和 Excel 报告以邮件形式发送给指定收件人。必须在 write_summary 之后执行，且仅当用户提供了邮件地址时使用。这是 Pipeline 的最后一步。",
		func(_ context.Context, p *SendEmailParams) (string, error) {
			if p.To == "" {
				return "", fmt.Errorf("收件人邮箱地址不能为空")
			}
			args := []string{"--to", p.To}
			if p.Subject != "" {
				args = append(args, "--subject", p.Subject)
			}
			return runScript(script, args...)
		},
	)
}

// ── 8. compare_period ─────────────────────────────────────────────────────────

type ComparePeriodParams struct {
	CompareStart string `json:"compare_start" jsonschema:"required,description=参考周期开始日期（YYYY-MM-DD）。环比Q4→Q3: 2024-07-01；同比Q4 2023: 2023-10-01。"`
	CompareEnd   string `json:"compare_end"   jsonschema:"required,description=参考周期结束日期（YYYY-MM-DD）。环比Q4→Q3: 2024-09-30；同比Q4 2023: 2023-12-31。"`
	Region       string `json:"region,omitempty" jsonschema:"description=区域过滤，与 filter_data 使用的值保持一致（如 华东），不指定则全区域对比。"`
}

func newComparePeriodTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "compare_period", "scripts", "compare.py")
	return utils.InferTool(
		"compare_period",
		"将当前周期销售指标与参考周期（环比/同比）对比，计算收入/订单量增长率，输出 tmp/comparison.json。在 filter_data 之后执行，用户提到\"同比\"、\"环比\"、\"对比\"、\"增长\"时使用。",
		func(_ context.Context, p *ComparePeriodParams) (string, error) {
			if p.CompareStart == "" || p.CompareEnd == "" {
				return "", fmt.Errorf("compare_start 和 compare_end 不能为空")
			}
			args := []string{"--compare-start", p.CompareStart, "--compare-end", p.CompareEnd}
			if p.Region != "" {
				args = append(args, "--region", p.Region)
			}
			return runScript(script, args...)
		},
	)
}

// ── 9. segment_analysis ───────────────────────────────────────────────────────

type SegmentAnalysisParams struct {
	TopN int `json:"top_n,omitempty" jsonschema:"description=展示前 N 个客户等级和类目，默认 5。,default=5"`
}

func newSegmentAnalysisTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "segment_analysis", "scripts", "segment.py")
	return utils.InferTool(
		"segment_analysis",
		"按客户等级（VIP/高级/普通）×产品类目进行交叉分层分析，输出 tmp/segments.json。在 filter_data 之后执行，用户提到\"分层\"、\"客户等级\"、\"类目占比\"、\"哪类客户\"时使用。",
		func(_ context.Context, p *SegmentAnalysisParams) (string, error) {
			args := []string{}
			if p.TopN > 0 {
				args = append(args, "--top-n", fmt.Sprintf("%d", p.TopN))
			}
			return runScript(script, args...)
		},
	)
}

// ── 10. alert_anomaly ─────────────────────────────────────────────────────────

type AlertAnomalyParams struct {
	To        string  `json:"to"                 jsonschema:"required,description=告警邮件收件人地址，从用户指令中提取。"`
	Threshold float64 `json:"threshold,omitempty" jsonschema:"description=严重异常的 z-score 阈值，默认 5.0σ。超过此值的异常才会触发告警。,default=5.0"`
}

func newAlertAnomalyTool(skillsDir string) (tool.InvokableTool, error) {
	script := filepath.Join(skillsDir, "alert_anomaly", "scripts", "alert.py")
	return utils.InferTool(
		"alert_anomaly",
		"对严重异常订单（z-score ≥ 阈值）发送紧急告警邮件，必须在 detect_anomaly 之后执行。与 send_email 不同：这是针对高危异常的即时告警，不含完整报告。用户提到\"告警\"、\"紧急通知\"、\"立即发送\"时使用。",
		func(_ context.Context, p *AlertAnomalyParams) (string, error) {
			if p.To == "" {
				return "", fmt.Errorf("告警收件人不能为空")
			}
			args := []string{"--to", p.To}
			if p.Threshold > 0 {
				args = append(args, "--threshold", fmt.Sprintf("%.1f", p.Threshold))
			}
			return runScript(script, args...)
		},
	)
}

// ── 公开接口 ──────────────────────────────────────────────────────────────────

// SkillNames 是所有 Skill Tool 的名称集合，用于在事件流中识别 Skill 调用。
var SkillNames = map[string]bool{
	"fetch_data":      true,
	"filter_data":     true,
	"compute_kpi":     true,
	"detect_anomaly":  true,
	"export_excel":    true,
	"write_summary":   true,
	"send_email":      true,
	"compare_period":  true,
	"segment_analysis": true,
	"alert_anomaly":   true,
}

// NewSkillTools 创建全部 10 个 Skill Tool，skillsDir 为 skills/ 目录的路径（绝对或相对均可）。
func NewSkillTools(skillsDir string) ([]tool.InvokableTool, error) {
	absDir, err := filepath.Abs(skillsDir)
	if err != nil {
		return nil, fmt.Errorf("resolve skillsDir: %w", err)
	}

	constructors := []func(string) (tool.InvokableTool, error){
		newFetchDataTool,
		newFilterDataTool,
		newComputeKPITool,
		newDetectAnomalyTool,
		newExportExcelTool,
		newWriteSummaryTool,
		newSendEmailTool,
		newComparePeriodTool,
		newSegmentAnalysisTool,
		newAlertAnomalyTool,
	}

	tools := make([]tool.InvokableTool, 0, len(constructors))
	for _, ctor := range constructors {
		t, err := ctor(absDir)
		if err != nil {
			return nil, err
		}
		tools = append(tools, t)
	}
	return tools, nil
}
