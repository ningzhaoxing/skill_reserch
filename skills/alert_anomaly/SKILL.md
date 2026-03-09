---
name: alert_anomaly
description: Send an URGENT alert email for high-severity anomalies (z-score above threshold). Use this skill AFTER detect_anomaly when the user mentions "告警", "紧急通知", "立即发送", "高危", or specifies a separate alert recipient. This is DIFFERENT from send_email which sends the full analysis report.
---

# Alert Anomaly Skill

## Instructions

1. Extract the **alert recipient** email from the user's request.
   - Look for patterns like "发告警给 xxx@xxx.com", "alert to xxx", "紧急通知 xxx"

2. Run the alert script:
   ```
   python3 {base_dir}/scripts/alert.py --to RECIPIENT_EMAIL [--threshold 5.0]
   ```
   - `--threshold`: z-score threshold for "critical" anomaly (default: 5.0σ)
   - Only anomalies with |z-score| ≥ threshold are included in the alert

3. The script reads `tmp/anomalies.json` (output of detect_anomaly) and sends (or dry-runs) an urgent alert for critical-level anomalies only.

## Output
- Console confirmation: number of critical anomalies sent and recipient

## Important
- Must run **AFTER** `detect_anomaly`
- This is an **urgent point alert**, NOT the full report email (`send_email`)
- If no anomalies exceed the threshold, the script exits gracefully without sending

## Next Step
After alerting, you may continue with **export_excel** → **write_summary** → **send_email** for the full report.
