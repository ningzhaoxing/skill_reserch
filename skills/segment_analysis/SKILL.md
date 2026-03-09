---
name: segment_analysis
description: Analyze sales breakdown by customer tier (VIP/高级/普通) and product category, producing a cross-table of revenue contribution. Use this skill after filter_data when the user mentions "分层", "客户等级", "类目占比", "哪类客户贡献最高", or wants to understand which segment drives revenue.
---

# Segment Analysis Skill

## Instructions

1. Run the segment script:
   ```
   python3 {base_dir}/scripts/segment.py [--top-n 5]
   ```
   - `--top-n`: number of top tiers/categories to show (default: 5)

2. The script reads `tmp/filtered_sales.json` and produces a customer_tier × product_category cross-table.

## Output
- File: `tmp/segments.json`
- Contains:
  - `by_customer_tier`: revenue and share % for each tier (VIP / 高级 / 普通)
  - `by_category`: revenue and share % for each product category
  - `cross_table`: matrix of revenue per tier × category

## Next Step
Proceed to **export_excel** or **write_summary**.
