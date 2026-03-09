#!/usr/bin/env python3
"""send_email skill: Send summary and Excel report via SMTP (or dry-run if unconfigured)."""
import argparse, os, sys

ROOT    = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
SUM_F   = os.path.join(ROOT, "output", "summary.txt")
EXCEL_F = os.path.join(ROOT, "output", "sales_report.xlsx")

def find_excel():
    """Find any .xlsx file in output/"""
    out_dir = os.path.join(ROOT, "output")
    if not os.path.isdir(out_dir):
        return None
    for f in sorted(os.listdir(out_dir)):
        if f.endswith(".xlsx"):
            return os.path.join(out_dir, f)
    return None

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--to",      required=True, help="Recipient email address")
    p.add_argument("--subject", default="销售分析报告 Sales Analysis Report")
    args = p.parse_args()

    # Read summary body
    if not os.path.exists(SUM_F):
        print(f"[ERROR] summary.txt not found. Run write_summary first.", file=sys.stderr)
        sys.exit(1)
    with open(SUM_F, encoding="utf-8") as f:
        body = f.read()

    excel_path = find_excel() or EXCEL_F

    smtp_host = os.getenv("SMTP_HOST", "")
    smtp_user = os.getenv("SMTP_USER", "")
    smtp_pass = os.getenv("SMTP_PASS", "")
    smtp_port = int(os.getenv("SMTP_PORT", "465"))

    if not smtp_host or not smtp_user:
        # Dry-run mode
        print("[send_email] DRY-RUN mode (SMTP not configured)")
        print(f"  To:         {args.to}")
        print(f"  Subject:    {args.subject}")
        print(f"  Body:       {body[:120]}...")
        attachment_status = f"✓ {os.path.basename(excel_path)}" if os.path.exists(excel_path) else "✗ Excel file not found"
        print(f"  Attachment: {attachment_status}")
        print(f"[send_email] Email would be sent to {args.to} (dry-run OK)")
        return

    # Real SMTP send
    import smtplib, ssl
    from email.mime.multipart import MIMEMultipart
    from email.mime.text      import MIMEText
    from email.mime.base      import MIMEBase
    from email                import encoders

    msg = MIMEMultipart()
    msg["From"]    = smtp_user
    msg["To"]      = args.to
    msg["Subject"] = args.subject
    msg.attach(MIMEText(body, "plain", "utf-8"))

    if os.path.exists(excel_path):
        with open(excel_path, "rb") as f:
            part = MIMEBase("application", "octet-stream")
            part.set_payload(f.read())
        encoders.encode_base64(part)
        part.add_header("Content-Disposition", f'attachment; filename="{os.path.basename(excel_path)}"')
        msg.attach(part)

    ctx = ssl.create_default_context()
    with smtplib.SMTP_SSL(smtp_host, smtp_port, context=ctx) as server:
        server.login(smtp_user, smtp_pass)
        server.sendmail(smtp_user, args.to, msg.as_string())

    print(f"[send_email] Email sent to {args.to} with subject '{args.subject}'")

if __name__ == "__main__":
    main()
