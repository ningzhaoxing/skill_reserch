---
name: write_summary
description: Generate a concise text summary of the sales analysis results. Use this skill after compute_kpi (and optionally detect_anomaly) to produce a human-readable report in Chinese or English.
---

# Write Summary Skill

## Instructions

1. Determine the language from the user's request:
   - If the user wrote in Chinese → `--lang zh`
   - If the user wrote in English → `--lang en`
   - Default: `--lang zh`

2. Run the summarize script:
   ```
   python3 {base_dir}/scripts/summarize.py [--lang zh]
   ```

3. The script reads `tmp/kpi.json` and `tmp/anomalies.json` (if exists) and writes `output/summary.txt`.

## Output
- File: `output/summary.txt`
- Length: 200–400 characters (Chinese) or 150–300 words (English)
- Structure:
  1. Overview (period, region, total revenue)
  2. Highlights (top products, growth trend)
  3. Risk alerts (anomaly count and examples, if any)
  4. Recommendation (1-2 sentences)

## Next Step
If the user asked to send the results by email, proceed to **send_email**.
