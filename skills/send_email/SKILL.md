---
name: send_email
description: Send the analysis report and summary to a specified email address. Use this skill LAST, after export_excel and write_summary, when the user provides an email address to send results to.
---

# Send Email Skill

## Instructions

1. Extract the recipient email address from the user's request.
   - Look for patterns like "发到 xxx@xxx.com", "send to xxx@xxx.com", "发给 xxx"
   - If no email address is found, ask the user to provide one before proceeding.

2. Build the email subject automatically:
   - Pattern: "销售分析报告 - {period} {region}" (Chinese)
   - Pattern: "Sales Analysis Report - {period} {region}" (English)

3. Run the send script:
   ```
   python3 {base_dir}/scripts/send.py --to RECIPIENT_EMAIL [--subject "EMAIL_SUBJECT"]
   ```

4. The script reads `output/summary.txt` as email body and attaches `output/sales_report.xlsx` (or the actual filename from export_excel).

## Output
- Confirmation message with: recipient, subject, attachment filename, send status

## Environment Variables Required
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` — SMTP credentials
- If not configured, the script will run in **dry-run mode** (prints email content without sending)

## Important
This is the FINAL step. After send_email completes, summarize the entire pipeline results to the user.
