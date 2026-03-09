package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	openaimodel "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/middlewares/skill"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"skill_demo/backend"
	"skill_demo/executor"
	"skill_demo/recorder"
	"skill_demo/skilltools"
	"skill_demo/testcases"
)

// ── 系统提示词 ────────────────────────────────────────────────────────────────

const systemPromptSkillMode = `你是一名专业的销售数据分析师，具备通过 Skill Pipeline 完成端到端数据分析的能力。

## 工作方式
你拥有两类工具：
1. **skill 工具**：加载某个 Skill 的完整操作说明（每次只能加载一个）。
2. **execute 工具**：执行 shell 命令（仅限 python3），用于运行 Skill 指定的 Python 脚本。

**每个 Skill 的执行流程**：
① 调用 skill 工具加载该 Skill → ② 阅读返回的操作说明 → ③ 调用 execute 工具执行对应脚本 → ④ 确认输出正常后，继续下一个 Skill。

## 可用 Skills（10 个）

### 必选基础链
| 顺序 | Skill 名称  | 作用                | 触发条件         |
|------|------------|---------------------|------------------|
| 1    | fetch_data  | 从数据库提取原始数据 | 始终第一个执行   |
| 2    | filter_data | 按时间/区域过滤     | 始终第二个执行   |

### 分析节点（filter_data 之后，可并行）
| Skill 名称       | 作用                              | 触发条件                             |
|-----------------|-----------------------------------|--------------------------------------|
| compute_kpi     | 计算 KPI、Top 产品排名             | 需要统计/排名时                      |
| compare_period  | 同比/环比分析                     | 用户提到"同比"/"环比"/"对比"/"增长"   |
| segment_analysis| 客户等级 × 类目交叉分层            | 用户提到"分层"/"客户等级"/"类目占比"  |
| detect_anomaly  | 3σ 异常检测                       | 用户提到"异常"/"检查"                |

### 输出节点（分析完成后）
| Skill 名称    | 作用                         | 触发条件                           |
|--------------|------------------------------|------------------------------------|
| alert_anomaly | 发送紧急异常告警              | detect_anomaly 后 + 用户要"告警"   |
| export_excel  | 导出多 Sheet Excel 报告      | 用户要"导出"/"Excel"               |
| write_summary | 生成文字分析摘要              | export_excel 后，或用户要摘要时    |
| send_email    | 发送完整报告邮件              | 用户提供了邮件地址（非告警邮件）   |

## 路径规则
- 项目根目录：脚本所在 skills/{skill_name}/scripts/ 的上三级目录
- 中间产物：{root}/tmp/（脚本间传递数据）；最终输出：{root}/output/
- **execute 工具执行时，必须使用脚本的绝对路径**

## 时间范围速查
- Q1: 2024-01-01 ~ 2024-03-31 | Q2: 2024-04-01 ~ 2024-06-30
- Q3: 2024-07-01 ~ 2024-09-30 | Q4: 2024-10-01 ~ 2024-12-31
- 上半年: 2024-01-01 ~ 2024-06-30 | 全年: 2024-01-01 ~ 2024-12-31
- 最近一个季度 = Q4 2024 (2024-10-01 ~ 2024-12-31)

## 执行原则
- **严格按依赖顺序执行**：fetch → filter → 分析节点 → 输出节点
- alert_anomaly 必须在 detect_anomaly 之后；send_email 必须在 write_summary 之后
- 若用户指令不需要某个 Skill，直接跳过，不要多余调用
- 所有 Skill 执行完成后，向用户汇报完整执行结果摘要`

const systemPromptToolMode = `你是一名专业的销售数据分析师，具备通过调用工具完成端到端数据分析的能力。

## 可用工具（10 个）

### 必选基础工具
| 顺序 | 工具名称    | 作用                | 触发条件       |
|------|------------|---------------------|----------------|
| 1    | fetch_data  | 从数据库提取原始数据 | 始终第一个调用 |
| 2    | filter_data | 按时间/区域过滤     | 始终第二个调用 |

### 分析工具（filter_data 之后，可并行）
| 工具名称         | 作用                              | 触发条件                             |
|-----------------|-----------------------------------|--------------------------------------|
| compute_kpi     | 计算 KPI、Top 产品排名             | 需要统计/排名时                      |
| compare_period  | 同比/环比分析                     | 用户提到"同比"/"环比"/"对比"/"增长"   |
| segment_analysis| 客户等级 × 类目交叉分层            | 用户提到"分层"/"客户等级"/"类目占比"  |
| detect_anomaly  | 3σ 异常检测                       | 用户提到"异常"/"检查"                |

### 输出工具（分析完成后）
| 工具名称      | 作用                        | 触发条件                           |
|--------------|-----------------------------|------------------------------------|
| alert_anomaly | 发送紧急异常告警            | detect_anomaly 后 + 用户要"告警"   |
| export_excel  | 导出多 Sheet Excel 报告    | 用户要"导出"/"Excel"               |
| write_summary | 生成文字分析摘要            | export_excel 后，或用户要摘要时    |
| send_email    | 发送完整报告邮件            | 用户提供了邮件地址（非告警邮件）   |

## 时间范围速查
- Q1: 2024-01-01 ~ 2024-03-31 | Q2: 2024-04-01 ~ 2024-06-30
- Q3: 2024-07-01 ~ 2024-09-30 | Q4: 2024-10-01 ~ 2024-12-31
- 上半年: 2024-01-01 ~ 2024-06-30 | 全年: 2024-01-01 ~ 2024-12-31
- 最近一个季度 = Q4 2024 (2024-10-01 ~ 2024-12-31)

## 执行原则
- **严格按依赖顺序**：fetch → filter → 分析工具 → 输出工具
- alert_anomaly 必须在 detect_anomaly 之后；send_email 必须在 write_summary 之后
- 若用户指令不需要某个工具，直接跳过
- 从用户指令中提取时间范围和区域参数（区域传入时去掉"区"字，如"华东区"→"华东"）
- 所有工具执行完成后，向用户汇报完整执行结果摘要`

// ── Skill 检测器 ──────────────────────────────────────────────────────────────

// SkillDetector 判断一次 tool call 是否为 Skill 激活，并返回 Skill 名称
type SkillDetector func(toolName, toolArgs string) (skillName string, isSkill bool)

// middlewareDetector 识别 Skill Middleware 模式下的 skill() 调用
func middlewareDetector(name, args string) (string, bool) {
	if name != "skill" {
		return "", false
	}
	var a struct {
		Skill string `json:"skill"`
	}
	if json.Unmarshal([]byte(args), &a) == nil && a.Skill != "" {
		return a.Skill, true
	}
	return "", false
}

// toolDetector 识别 Tool 模式下直接调用 Skill 同名工具
func toolDetector(name, _ string) (string, bool) {
	if skilltools.SkillNames[name] {
		return name, true
	}
	return "", false
}

// ── main ──────────────────────────────────────────────────────────────────────

func main() {
	_ = godotenv.Load()

	apiKey := os.Getenv("MOONSHOT_API_KEY")
	if apiKey == "" {
		log.Fatal("MOONSHOT_API_KEY is not set. Please set it in .env or environment variables.")
	}

	ctx := context.Background()

	cleanDir("tmp")
	cleanDir("output")

	// ── Skill Middleware Agent ────────────────────────────────────────────────
	skillAgent, err := buildSkillAgent(ctx, apiKey)
	if err != nil {
		log.Fatalf("skill agent: %v", err)
	}

	// ── Tool Agent ───────────────────────────────────────────────────────────
	toolAgent, err := buildToolAgent(ctx, apiKey)
	if err != nil {
		log.Fatalf("tool agent: %v", err)
	}

	skillRunner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: skillAgent})
	toolRunner  := adk.NewRunner(ctx, adk.RunnerConfig{Agent: toolAgent})

	recSkill := recorder.New("Skill-Middleware (Kimi)")
	recTool  := recorder.New("Tool-Calling (Kimi)")

	// ── 运行评测 ─────────────────────────────────────────────────────────────
	fmt.Println("\n" + repeat("=", 70))
	fmt.Println("  Kimi Skill 调用准确率评测 — 销售数据分析 Pipeline")
	fmt.Println("  模式 A: Skill Middleware（渐进式披露）")
	fmt.Println("  模式 B: Tool Calling（直接工具调用）")
	fmt.Println(repeat("=", 70))

	for _, tc := range testcases.All {
		fmt.Printf("\n[TC-%02d] %s\n", tc.ID, tc.Description)
		fmt.Printf("指令: %s\n", tc.Instruction)
		fmt.Println(repeat("-", 60))

		// ── 模式 A: Skill Middleware ─────────────────────────────────────
		fmt.Println("▶ 模式 A (Skill Middleware):")
		cleanDir("tmp")
		cleanDir("output")
		taskA := recSkill.NewTask(tc.ID, tc.Instruction, tc.ExpectedSkills)
		skillsA, answerA, errA := runTask(ctx, skillRunner, tc.Instruction, middlewareDetector)
		taskA.EndTime      = time.Now()
		taskA.ActualSkills = skillsA
		taskA.FinalAnswer  = answerA
		if errA != nil {
			taskA.Error = errA.Error()
			fmt.Printf("  [ERROR] %v\n", errA)
		}
		totalA, detailA := taskA.Score()
		fmt.Printf("  Skills : %s\n", joinSkills(skillsA))
		fmt.Printf("  命中: %d/%d  顺序: %d/5  总分: %d  耗时: %dms\n",
			detailA["skill_match"], len(tc.ExpectedSkills), detailA["order"], totalA,
			taskA.Latency().Milliseconds())

		// ── 模式 B: Tool Calling ─────────────────────────────────────────
		fmt.Println("▶ 模式 B (Tool Calling):")
		cleanDir("tmp")
		cleanDir("output")
		taskB := recTool.NewTask(tc.ID, tc.Instruction, tc.ExpectedSkills)
		skillsB, answerB, errB := runTask(ctx, toolRunner, tc.Instruction, toolDetector)
		taskB.EndTime      = time.Now()
		taskB.ActualSkills = skillsB
		taskB.FinalAnswer  = answerB
		if errB != nil {
			taskB.Error = errB.Error()
			fmt.Printf("  [ERROR] %v\n", errB)
		}
		totalB, detailB := taskB.Score()
		fmt.Printf("  Skills : %s\n", joinSkills(skillsB))
		fmt.Printf("  命中: %d/%d  顺序: %d/5  总分: %d  耗时: %dms\n",
			detailB["skill_match"], len(tc.ExpectedSkills), detailB["order"], totalB,
			taskB.Latency().Milliseconds())
	}

	// ── 分项报告 + 对比汇总 ──────────────────────────────────────────────────
	recSkill.PrintReport()
	recTool.PrintReport()
	printComparison(recSkill, recTool)
}

// ── Agent 构建 ────────────────────────────────────────────────────────────────

func buildSkillAgent(ctx context.Context, apiKey string) (adk.Agent, error) {
	skillBackend, err := backend.NewLocalBackend("skills")
	if err != nil {
		return nil, fmt.Errorf("skill backend: %w", err)
	}
	matters, _ := skillBackend.List(ctx)
	fmt.Printf("Skill Middleware — Loaded %d skills: ", len(matters))
	for i, m := range matters {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(m.Name)
	}
	fmt.Println()

	skillMW, err := skill.NewChatModelAgentMiddleware(ctx, &skill.Config{
		Backend: skillBackend,
	})
	if err != nil {
		return nil, fmt.Errorf("skill middleware: %w", err)
	}

	execTool, err := executor.NewExecuteTool()
	if err != nil {
		return nil, fmt.Errorf("execute tool: %w", err)
	}

	chatModel, err := newKimiModel(ctx, apiKey)
	if err != nil {
		return nil, err
	}

	return adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "SalesAnalysisAgent_SkillMode",
		Description: "Sales analysis agent using Skill Middleware (progressive disclosure)",
		Instruction: systemPromptSkillMode,
		Model:       chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{execTool},
			},
		},
		Handlers: []adk.ChatModelAgentMiddleware{skillMW},
	})
}

func buildToolAgent(ctx context.Context, apiKey string) (adk.Agent, error) {
	allTools, err := skilltools.NewSkillTools("skills")
	if err != nil {
		return nil, fmt.Errorf("skill tools: %w", err)
	}
	fmt.Printf("Tool Calling — Loaded %d skill tools\n", len(allTools))

	baseTools := make([]tool.BaseTool, len(allTools))
	for i, t := range allTools {
		baseTools[i] = t
	}

	chatModel, err := newKimiModel(ctx, apiKey)
	if err != nil {
		return nil, err
	}

	return adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "SalesAnalysisAgent_ToolMode",
		Description: "Sales analysis agent using direct Tool Calling",
		Instruction: systemPromptToolMode,
		Model:       chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: baseTools,
			},
		},
	})
}

func newKimiModel(ctx context.Context, apiKey string) (*openaimodel.ChatModel, error) {
	return openaimodel.NewChatModel(ctx, &openaimodel.ChatModelConfig{
		APIKey:  apiKey,
		BaseURL: "https://api.moonshot.cn/v1",
		Model:   "moonshot-v1-8k",
	})
}

// ── 任务执行 ──────────────────────────────────────────────────────────────────

func runTask(
	ctx context.Context,
	runner *adk.Runner,
	query string,
	detect SkillDetector,
) ([]recorder.SkillCall, string, error) {
	var skills []recorder.SkillCall
	var answer string
	order := 0

	iter := runner.Query(ctx, query)
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return skills, answer, event.Err
		}
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		mv := event.Output.MessageOutput
		msg, err := mv.GetMessage()
		if err != nil || msg == nil {
			continue
		}

		if mv.Role == schema.Assistant {
			for _, tc := range msg.ToolCalls {
				if skillName, ok := detect(tc.Function.Name, tc.Function.Arguments); ok {
					order++
					sc := recorder.SkillCall{
						SkillName: skillName,
						Order:     order,
						Timestamp: time.Now(),
					}
					skills = append(skills, sc)
					fmt.Printf("    [SKILL] %d. %s\n", order, skillName)
				}
			}
			if len(msg.ToolCalls) == 0 && msg.Content != "" {
				answer = msg.Content
			}
		}
	}
	return skills, answer, nil
}

// ── 对比报告 ──────────────────────────────────────────────────────────────────

func printComparison(recA, recB *recorder.Recorder) {
	fmt.Println("\n" + repeat("=", 70))
	fmt.Println("  模式对比汇总")
	fmt.Println(repeat("=", 70))
	fmt.Printf("%-30s  %-18s  %s\n", "指标", "Skill-Middleware", "Tool-Calling")
	fmt.Println(repeat("-", 70))

	statsA := recA.Stats()
	statsB := recB.Stats()

	fmt.Printf("%-30s  %-18d  %d\n", "总用例数", statsA.Total, statsB.Total)
	fmt.Printf("%-30s  %-18d  %d\n", "Skill 完全命中", statsA.FullMatch, statsB.FullMatch)
	fmt.Printf("%-30s  %-17.1f%%  %.1f%%\n", "命中率",
		percent(statsA.FullMatch, statsA.Total),
		percent(statsB.FullMatch, statsB.Total))
	fmt.Printf("%-30s  %-18.1f  %.1f\n", "平均总分", statsA.AvgScore, statsB.AvgScore)
	fmt.Printf("%-30s  %-16dms  %dms\n", "平均耗时", statsA.AvgLatencyMs, statsB.AvgLatencyMs)
	fmt.Println(repeat("=", 70))

	winner := "平局"
	if statsA.AvgScore > statsB.AvgScore {
		winner = "Skill-Middleware 胜出 🏆"
	} else if statsB.AvgScore > statsA.AvgScore {
		winner = "Tool-Calling 胜出 🏆"
	}
	fmt.Printf("  综合评分结论: %s\n", winner)
	fmt.Println(repeat("=", 70))
}

func percent(n, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) / float64(total) * 100
}

// ── 工具函数 ──────────────────────────────────────────────────────────────────

func joinSkills(calls []recorder.SkillCall) string {
	if len(calls) == 0 {
		return "(none)"
	}
	s := ""
	for i, c := range calls {
		if i > 0 {
			s += " → "
		}
		s += c.SkillName
	}
	return s
}

func cleanDir(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() {
			os.Remove(dir + "/" + e.Name())
		}
	}
}

func repeat(s string, n int) string {
	r := ""
	for i := 0; i < n; i++ {
		r += s
	}
	return r
}
