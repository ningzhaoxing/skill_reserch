---
name: detect_anomaly
description: Detect abnormal orders in the sales data using the 3-sigma statistical rule. Use this skill after filter_data when the user asks about anomalies, outliers, suspicious orders, or unusual transactions.
---

# Detect Anomaly Skill

## Instructions

1. Determine the sigma threshold from the user's request:
   - "严格" / "strict" → `--sigma 2.5`
   - "宽松" / "loose" → `--sigma 3.5`
   - Default: `--sigma 3.0` (standard 3σ rule)

2. Run the detect script:
   ```
   python3 {base_dir}/scripts/detect.py [--sigma 3.0]
   ```

3. The script reads `tmp/filtered_sales.json` and outputs `tmp/anomalies.json`.

## Detection Method
- Computes mean and standard deviation of order amounts
- Flags any order where `|amount - mean| > sigma * std` as anomalous
- Records the z-score and reason for each flagged order

## Output
- File: `tmp/anomalies.json`
- Each anomaly record contains: id, date, region, product, amount, z_score, reason

## Next Step
Proceed to **export_excel** and/or **write_summary** after this skill completes.
