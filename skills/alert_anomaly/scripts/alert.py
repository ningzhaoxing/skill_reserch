#!/usr/bin/env python3
"""alert_anomaly skill: Send urgent alert for high-severity anomalies (dry-run if unconfigured)."""
import argparse, json, os, sys

ROOT      = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
ANOMALY_F = os.path.join(ROOT, "tmp", "anomalies.json")


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--to",        required=True,        help="Alert recipient email address")
    p.add_argument("--threshold", type=float, default=5.0,
                   help="z-score threshold for critical anomaly (default: 5.0σ)")
    args = p.parse_args()

    if not os.path.exists(ANOMALY_F):
        print("[ERROR] anomalies.json not found. Run detect_anomaly first.", file=sys.stderr)
        sys.exit(1)

    with open(ANOMALY_F, encoding="utf-8") as f:
        anomalies = json.load(f)
    # anomalies is a list
    if isinstance(anomalies, dict):
        anomalies = anomalies.get("anomalies", [])

    critical = [a for a in anomalies if abs(a.get("z_score", 0)) >= args.threshold]

    if not critical:
        print(f"[alert_anomaly] No critical anomalies found (threshold={args.threshold}σ). Alert skipped.")
        return

    subject = f"[紧急告警] 检测到 {len(critical)} 笔严重异常订单"
    lines = [f"共检测到 {len(critical)} 笔严重异常订单（z-score ≥ {args.threshold}σ）：\n"]
    for a in critical[:10]:
        lines.append(
            f"  - 订单 #{a.get('id', 'N/A')}  日期: {a.get('date', 'N/A')}  "
            f"地区: {a.get('region', 'N/A')}  "
            f"金额: ¥{a.get('amount', 0):,.2f}  z={a.get('z_score', 0):.1f}σ"
        )
    if len(critical) > 10:
        lines.append(f"  ... 及其余 {len(critical) - 10} 笔")
    body = "\n".join(lines)

    smtp_host = os.getenv("SMTP_HOST", "")
    smtp_user = os.getenv("SMTP_USER", "")

    if not smtp_host or not smtp_user:
        print(f"[alert_anomaly] DRY-RUN mode (SMTP not configured)")
        print(f"  To:      {args.to}")
        print(f"  Subject: {subject}")
        print(f"  Body:\n{body}")
        print(f"[alert_anomaly] {len(critical)} critical anomalies would be alerted to {args.to} (dry-run OK)")
        return

    import smtplib, ssl
    from email.mime.text import MIMEText
    smtp_pass = os.getenv("SMTP_PASS", "")
    smtp_port = int(os.getenv("SMTP_PORT", "465"))
    msg = MIMEText(body, "plain", "utf-8")
    msg["From"]    = smtp_user
    msg["To"]      = args.to
    msg["Subject"] = subject
    ctx = ssl.create_default_context()
    with smtplib.SMTP_SSL(smtp_host, smtp_port, context=ctx) as server:
        server.login(smtp_user, smtp_pass)
        server.sendmail(smtp_user, args.to, msg.as_string())

    print(f"[alert_anomaly] Urgent alert sent to {args.to}: {len(critical)} critical anomalies")


if __name__ == "__main__":
    main()
