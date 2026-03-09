---
name: export_excel
description: Export the analysis results to a formatted Excel report with multiple sheets and charts. Use this skill after compute_kpi (and optionally detect_anomaly) when the user asks to export, download, or save a report.
---

# Export Excel Skill

## Instructions

1. Determine the output filename:
   - Use the pattern: `sales_report_<period>_<region>.xlsx`
   - Example: `sales_report_2024Q4_华东.xlsx`
   - Default: `sales_report.xlsx`

2. Run the export script:
   ```
   python3 {base_dir}/scripts/export.py [--output sales_report.xlsx]
   ```

3. The script reads `tmp/kpi.json` and `tmp/anomalies.json` (if exists) and generates the Excel file.

## Output Excel Structure
- **Sheet "Summary"**: KPI overview (total revenue, avg order, order count, growth rate)
- **Sheet "Top Products"**: Ranked product table with revenue and quantity
- **Sheet "Raw Data"**: Filtered sales records (all columns)
- **Sheet "Anomalies"**: Abnormal orders with z-score (only if anomalies.json exists)
- **Sheet "Charts"**: Monthly revenue trend line chart + regional pie chart

## Output
- File: `output/<filename>.xlsx`

## Next Step
Proceed to **write_summary** for the text summary, then **send_email** to deliver the report.
