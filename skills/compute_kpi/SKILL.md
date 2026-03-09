---
name: compute_kpi
description: Compute key business metrics from filtered sales data, including total revenue, growth rate, top N products, and regional breakdown. Use this skill after filter_data when the user wants performance analysis or rankings.
---

# Compute KPI Skill

## Instructions

1. Determine the top-N value from the user's request:
   - "Top 10 产品" → `--top-n 10`
   - "Top 5" → `--top-n 5`
   - Default: `--top-n 10`

2. Run the compute script:
   ```
   python3 {base_dir}/scripts/compute.py [--top-n 10]
   ```

3. The script reads `tmp/filtered_sales.json` and outputs `tmp/kpi.json`.

## Output
- File: `tmp/kpi.json`
- Contains:
  - `total_revenue`: total sales amount
  - `avg_order_amount`: average order value
  - `order_count`: number of orders
  - `top_products`: ranked list of top N products by revenue
  - `region_breakdown`: revenue share by region
  - `monthly_trend`: monthly revenue series for chart

## Next Step
Proceed to **export_excel** and/or **write_summary** after this skill completes.
