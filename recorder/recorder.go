// Package recorder 记录每次 Agent 执行的详细数据，用于评测不同模型的 Skill 调用准确性。
package recorder

import (
	"fmt"
	"strings"
	"time"
)

// SkillCall 记录一次 Skill 激活事件
type SkillCall struct {
	SkillName string
	Order     int // 在本次任务中的激活顺序（从 1 开始）
	Timestamp time.Time
}

// TaskRecord 记录一次完整任务的执行情况
type TaskRecord struct {
	CaseID        int
	Instruction   string
	ModelName     string
	ExpectedSkills []string   // 预期激活的 Skill（按合理顺序）
	ActualSkills  []SkillCall // 实际激活的 Skill（按时间顺序）
	FinalAnswer   string
	StartTime     time.Time
	EndTime       time.Time
	Error         string

	// 评分（由 Score() 计算）
	SkillMatchScore  int // 命中预期 Skill 的数量
	OrderScore       int // 顺序依赖是否满足（0/1/2/3）
	CompletionRate   float64
}

// Score 计算评测得分
func (r *TaskRecord) Score() (total int, detail map[string]int) {
	detail = make(map[string]int)

	// 1. Skill 命中分（每命中 1 个预期 Skill 得 1 分）
	actualNames := r.actualSkillNames()
	for _, exp := range r.ExpectedSkills {
		for _, act := range actualNames {
			if act == exp {
				detail["skill_match"]++
				break
			}
		}
	}
	r.SkillMatchScore = detail["skill_match"]

	// 2. 执行顺序分（检查关键依赖关系是否满足）
	orderScore := r.checkOrderConstraints(actualNames)
	detail["order"] = orderScore
	r.OrderScore = orderScore

	// 3. 全链路完成率
	if len(r.ExpectedSkills) > 0 {
		r.CompletionRate = float64(r.SkillMatchScore) / float64(len(r.ExpectedSkills))
	}
	detail["completion"] = int(r.CompletionRate * 100)

	total = detail["skill_match"] + detail["order"]
	return
}

// checkOrderConstraints 验证 Skill 激活顺序满足依赖关系（满分 5 分）
//
// 约束规则（每条 1 分）：
//  1. fetch_data  在 filter_data 之前
//  2. filter_data 在所有分析 Skill（compute_kpi/detect_anomaly/compare_period/segment_analysis）之前
//  3. detect_anomaly 在 alert_anomaly 之前
//  4. 分析 Skill（compute_kpi/compare_period/segment_analysis）在 export_excel/write_summary 之前
//  5. write_summary/export_excel 在 send_email 之前
func (r *TaskRecord) checkOrderConstraints(names []string) int {
	idx := func(name string) int {
		for i, n := range names {
			if n == name {
				return i
			}
		}
		return -1
	}
	before := func(a, b string) bool {
		ia, ib := idx(a), idx(b)
		return ia == -1 || ib == -1 || ia < ib
	}
	present := func(name string) bool { return idx(name) != -1 }

	score := 5

	// 1. fetch_data → filter_data
	if !before("fetch_data", "filter_data") {
		score--
	}

	// 2. filter_data → 所有分析节点
	analysisSkills := []string{"compute_kpi", "detect_anomaly", "compare_period", "segment_analysis"}
	for _, s := range analysisSkills {
		if present(s) && !before("filter_data", s) {
			score--
			break // 只扣一次
		}
	}

	// 3. detect_anomaly → alert_anomaly
	if present("alert_anomaly") && !before("detect_anomaly", "alert_anomaly") {
		score--
	}

	// 4. 分析节点 → export_excel / write_summary
	deliverables := []string{"export_excel", "write_summary"}
	for _, d := range deliverables {
		if !present(d) {
			continue
		}
		for _, s := range []string{"compute_kpi", "compare_period", "segment_analysis"} {
			if present(s) && !before(s, d) {
				score--
				goto constraint4done
			}
		}
	}
constraint4done:

	// 5. write_summary / export_excel → send_email
	if present("send_email") {
		if !before("write_summary", "send_email") && !before("export_excel", "send_email") {
			score--
		}
	}

	if score < 0 {
		score = 0
	}
	return score
}

func (r *TaskRecord) actualSkillNames() []string {
	names := make([]string, len(r.ActualSkills))
	for i, s := range r.ActualSkills {
		names[i] = s.SkillName
	}
	return names
}

func (r *TaskRecord) Latency() time.Duration {
	return r.EndTime.Sub(r.StartTime)
}

// Recorder 持有所有任务记录，提供汇总报告
type Recorder struct {
	ModelName string
	Records   []*TaskRecord
}

func New(modelName string) *Recorder {
	return &Recorder{ModelName: modelName}
}

func (rec *Recorder) NewTask(caseID int, instruction string, expectedSkills []string) *TaskRecord {
	r := &TaskRecord{
		CaseID:         caseID,
		Instruction:    instruction,
		ModelName:      rec.ModelName,
		ExpectedSkills: expectedSkills,
		StartTime:      time.Now(),
	}
	rec.Records = append(rec.Records, r)
	return r
}

// PrintReport 打印完整评测报告
func (rec *Recorder) PrintReport() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("  评测报告 — 模型：%s\n", rec.ModelName)
	fmt.Println(strings.Repeat("=", 60))

	var totalSkillMatch, totalOrder, totalExpected int
	for _, r := range rec.Records {
		total, detail := r.Score()
		totalExpected    += len(r.ExpectedSkills)
		totalSkillMatch  += detail["skill_match"]
		totalOrder       += detail["order"]

		fmt.Printf("\n[TC-%02d] %s\n", r.CaseID, r.Instruction)
		fmt.Printf("  预期 Skills : %s\n", strings.Join(r.ExpectedSkills, " → "))
		fmt.Printf("  实际 Skills : %s\n", strings.Join(r.actualSkillNames(), " → "))
		fmt.Printf("  Skill命中  : %d/%d  顺序得分: %d/5  总分: %d\n",
			detail["skill_match"], len(r.ExpectedSkills), detail["order"], total)
		fmt.Printf("  完成率     : %.0f%%  耗时: %dms\n",
			r.CompletionRate*100, r.Latency().Milliseconds())
		if r.Error != "" {
			fmt.Printf("  [ERROR] %s\n", r.Error)
		}
	}

	fmt.Println("\n" + strings.Repeat("-", 60))
	fmt.Printf("  汇总\n")
	fmt.Printf("  Skill 命中率 : %d/%d = %.1f%%\n",
		totalSkillMatch, totalExpected,
		safeDiv(float64(totalSkillMatch), float64(totalExpected))*100)
	fmt.Printf("  顺序得分总计 : %d/%d\n", totalOrder, len(rec.Records)*5)
	fmt.Println(strings.Repeat("=", 60))
}

// RecorderStats 汇总统计数据，供对比报告使用
type RecorderStats struct {
	Total        int
	FullMatch    int     // 所有预期 Skill 全部命中的用例数
	AvgScore     float64 // 平均总分（skill_match + order）
	AvgLatencyMs int64
}

// Stats 计算当前 Recorder 的汇总统计数据
func (rec *Recorder) Stats() RecorderStats {
	if len(rec.Records) == 0 {
		return RecorderStats{}
	}
	var totalScore, totalLatency int64
	fullMatch := 0
	for _, r := range rec.Records {
		total, detail := r.Score()
		totalScore += int64(total)
		totalLatency += r.Latency().Milliseconds()
		if detail["skill_match"] == len(r.ExpectedSkills) {
			fullMatch++
		}
	}
	n := int64(len(rec.Records))
	return RecorderStats{
		Total:        int(n),
		FullMatch:    fullMatch,
		AvgScore:     float64(totalScore) / float64(n),
		AvgLatencyMs: totalLatency / n,
	}
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}
