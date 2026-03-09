---
name: filter_data
description: Filter and clean the raw sales data by region, product category, or minimum order amount. Use this skill AFTER fetch_data to narrow down the dataset before analysis.
---

# Filter Data Skill

## Instructions

1. Read the user's filtering requirements:
   - Region (区域): 华东 / 华南 / 华北 / 华西 / all (default: all)
   - Category (类别): 电子 / 服装 / 食品 / 家居 / 体育 / all (default: all)
   - Min amount (最低金额): integer, default 0

2. Run the filter script:
   ```
   python3 {base_dir}/scripts/filter.py [--region 华东] [--category 电子] [--min-amount 1000]
   ```
   All parameters are optional. Omit any that are not specified by the user.

3. The script reads `tmp/raw_sales.json` and outputs `tmp/filtered_sales.json`.

## Output
- File: `tmp/filtered_sales.json`
- Format: Filtered JSON array (same schema as raw_sales.json) + metadata header with record count and applied filters

## Next Step
After filtering, you can run **compute_kpi** and/or **detect_anomaly** in parallel.
