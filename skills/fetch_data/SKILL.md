---
name: fetch_data
description: Query raw sales data from the SQLite database. Always use this skill FIRST when the user asks to analyze, report, or summarize sales data. Supports filtering by date range.
---

# Fetch Data Skill

## Instructions

1. Determine the time range from the user's request. Common patterns:
   - "Q4 2024" → `--start 2024-10-01 --end 2024-12-31`
   - "Q3 2024" → `--start 2024-07-01 --end 2024-09-30`
   - "上半年" / "H1 2024" → `--start 2024-01-01 --end 2024-06-30`
   - "全年" / "full year 2024" → `--start 2024-01-01 --end 2024-12-31`
   - If no time range specified, default to full year 2024.

2. Run the fetch script with absolute path:
   ```
   python3 {base_dir}/scripts/fetch.py --start YYYY-MM-DD --end YYYY-MM-DD
   ```

3. The script outputs `tmp/raw_sales.json` containing raw sales records.

## Output
- File: `tmp/raw_sales.json`
- Format: JSON array of sales records with fields: id, date, region, product, category, amount, quantity, customer_id

## Next Step
After fetching data, proceed to **filter_data** skill to apply region/category filters.
