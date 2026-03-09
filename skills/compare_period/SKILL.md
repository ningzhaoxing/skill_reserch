---
name: compare_period
description: Compare current period sales metrics against a reference period (QoQ or YoY). Use this skill after filter_data when the user asks about growth, comparison, trend, or uses terms like "同比", "环比", "对比上季度", "去年同期", "增长了多少".
---

# Compare Period Skill

## Instructions

1. Determine the **comparison period** from the user's request:
   - 环比（QoQ）: previous quarter
     - Q4→Q3: `--compare-start 2024-07-01 --compare-end 2024-09-30`
     - Q3→Q2: `--compare-start 2024-04-01 --compare-end 2024-06-30`
     - Q2→Q1: `--compare-start 2024-01-01 --compare-end 2024-03-31`
   - 同比（YoY）: same period last year
     - Q4 2024 vs Q4 2023: `--compare-start 2023-10-01 --compare-end 2023-12-31`
     - 全年 2024 vs 全年 2023: `--compare-start 2023-01-01 --compare-end 2023-12-31`
   - If user says "上季度"/"环比" → QoQ; "去年同期"/"同比" → YoY

2. Run the compare script:
   ```
   python3 {base_dir}/scripts/compare.py --compare-start YYYY-MM-DD --compare-end YYYY-MM-DD [--region 华东]
   ```
   - Pass `--region` only if the current analysis is filtered to a specific region (same as filter_data used).

3. The script reads `tmp/filtered_sales.json` as the current period and queries the DB directly for the reference period.

## Output
- File: `tmp/comparison.json`
- Contains: current metrics, reference period metrics, revenue/order growth rates (%)

## Next Step
Proceed to **segment_analysis** (if user wants breakdown by tier/category) or **export_excel**.
