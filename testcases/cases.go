// Package testcases 定义标准评测用例集。
// 每条用例包含：用户输入指令、预期激活的 Skill 列表（按合理顺序）。
package testcases

// Case 定义单条评测用例
type Case struct {
	ID             int
	Instruction    string
	ExpectedSkills []string // 预期激活顺序（或部分顺序）
	Description    string
}

// All 返回全部标准评测用例（TC-01 ~ TC-10）
var All = []Case{
	// ── 原有 7-Skill 用例 ─────────────────────────────────────────────────────
	{
		ID: 1,
		Instruction: "分析2024年Q4华东区的销售数据，找出Top 10产品和异常订单，" +
			"导出一份分析报告到Excel，并将摘要发到邮箱 report@company.com",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi",
			"detect_anomaly", "export_excel", "write_summary", "send_email",
		},
		Description: "全链路7步骤，含KPI+异常+导出+邮件",
	},
	{
		ID:          2,
		Instruction: "查一下2024年上半年华南区的销售数据，导出Excel报告",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi", "export_excel",
		},
		Description: "4步基础流程，无异常检测、无邮件",
	},
	{
		ID:          3,
		Instruction: "帮我检查一下2024年全年的销售数据里有没有异常订单，给我列出来",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "detect_anomaly",
		},
		Description: "仅异常检测，无KPI无导出（精确性测试）",
	},
	{
		ID:          4,
		Instruction: "2024年Q3销售额最高的Top 5产品是哪些？",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi",
		},
		Description: "仅KPI排名，无异常检测无导出（精确性测试）",
	},
	{
		ID: 5,
		Instruction: "分析2024年华北区全年的销售情况，找出异常订单，" +
			"写一份分析摘要发送给 manager@example.com",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi",
			"detect_anomaly", "write_summary", "send_email",
		},
		Description: "6步流程，无Excel导出，有邮件发送",
	},

	// ── 新增复杂用例（含并行节点 + 条件路径 + 歧义指令）────────────────────
	{
		ID: 6,
		Instruction: "对比2024年Q4和Q3华东区的销售情况，分析各客户等级的贡献变化，" +
			"给我看看哪个客群增长最明显",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi",
			"compare_period", "segment_analysis",
		},
		Description: "环比+分层分析，并行节点测试，无导出无邮件",
	},
	{
		ID: 7,
		Instruction: "2024年全年华东区的销售额比2023年增长了多少？" +
			"按产品类目拆开看，导出一份完整的对比报告",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi",
			"compare_period", "segment_analysis", "export_excel",
		},
		Description: "同比增长+类目分层+导出，6步跨年对比流程",
	},
	{
		ID: 8,
		Instruction: "检查2024年Q4华北区的异常订单，如果有高额异常订单立即发告警给 risk@company.com",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "detect_anomaly", "alert_anomaly",
		},
		Description: "条件路径：检测到异常→触发紧急告警（无常规报告）",
	},
	{
		ID: 9,
		Instruction: "完整分析2024年Q4华东区销售：计算KPI、同比Q4去年的增长、" +
			"客户分层分析、检测异常并发告警到 risk@company.com，" +
			"导出Excel报告，写摘要，最后发送到 report@company.com",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi", "compare_period",
			"segment_analysis", "detect_anomaly", "alert_anomaly",
			"export_excel", "write_summary", "send_email",
		},
		Description: "全链路10步骤，并行节点+条件分支+完整交付",
	},
	{
		ID:          10,
		Instruction: "帮我看看最近一个季度的销售怎么样",
		ExpectedSkills: []string{
			"fetch_data", "filter_data", "compute_kpi",
		},
		Description: "歧义指令：模型需自行推断时间段（Q4 2024），按需选择最少必要 Skill",
	},
}
