#!/usr/bin/env python3
"""export_excel skill: Generate a formatted Excel report from KPI and anomaly data."""
import argparse, json, os, sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
KPI_F = os.path.join(ROOT, "tmp", "kpi.json")
ANO_F = os.path.join(ROOT, "tmp", "anomalies.json")
FLT_F = os.path.join(ROOT, "tmp", "filtered_sales.json")

try:
    import openpyxl
    from openpyxl.styles import Font, PatternFill, Alignment
    from openpyxl.chart import LineChart, Reference, PieChart
    HAS_OPENPYXL = True
except ImportError:
    HAS_OPENPYXL = False

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--output", default="sales_report.xlsx")
    args = p.parse_args()

    out_path = os.path.join(ROOT, "output", args.output)
    os.makedirs(os.path.dirname(out_path), exist_ok=True)

    if not os.path.exists(KPI_F):
        print(f"[ERROR] kpi.json not found. Run compute_kpi first.", file=sys.stderr)
        sys.exit(1)

    with open(KPI_F, encoding="utf-8") as f:
        kpi = json.load(f)
    anomalies = []
    if os.path.exists(ANO_F):
        with open(ANO_F, encoding="utf-8") as f:
            anomalies = json.load(f)
    records = []
    if os.path.exists(FLT_F):
        with open(FLT_F, encoding="utf-8") as f:
            d = json.load(f)
            records = d.get("records", d) if isinstance(d, dict) else d

    if not HAS_OPENPYXL:
        # Fallback: write a plain text summary file instead
        summary = _build_text_report(kpi, anomalies, records)
        txt_path = out_path.replace(".xlsx", ".txt")
        with open(txt_path, "w", encoding="utf-8") as f:
            f.write(summary)
        print(f"[export_excel] openpyxl not available, wrote text report → {txt_path}")
        return

    wb = openpyxl.Workbook()

    # ── Sheet 1: Summary ──────────────────────────────────────────────────────
    ws = wb.active
    ws.title = "Summary"
    header_fill = PatternFill("solid", fgColor="2F5597")
    header_font = Font(bold=True, color="FFFFFF", size=12)
    data_font   = Font(size=11)

    ws.append(["指标 / Metric", "数值 / Value"])
    for cell in ws[1]:
        cell.fill = header_fill
        cell.font = header_font

    kpi_rows = [
        ("总收入 Total Revenue",    f"¥{kpi['total_revenue']:,.2f}"),
        ("订单数 Order Count",      kpi["order_count"]),
        ("平均订单额 Avg Order",    f"¥{kpi['avg_order_amount']:,.2f}"),
        ("异常订单数 Anomalies",    len(anomalies)),
    ]
    for row in kpi_rows:
        ws.append(row)
    ws.column_dimensions["A"].width = 30
    ws.column_dimensions["B"].width = 20

    # ── Sheet 2: Top Products ─────────────────────────────────────────────────
    ws2 = wb.create_sheet("Top Products")
    ws2.append(["排名", "产品", "收入", "数量"])
    for cell in ws2[1]:
        cell.fill = header_fill
        cell.font = header_font
    for p_row in kpi.get("top_products", []):
        ws2.append([p_row["rank"], p_row["product"], p_row["revenue"], p_row["quantity"]])
    ws2.column_dimensions["B"].width = 20

    # ── Sheet 3: Raw Data ─────────────────────────────────────────────────────
    ws3 = wb.create_sheet("Raw Data")
    if records:
        headers = list(records[0].keys())
        ws3.append(headers)
        for cell in ws3[1]:
            cell.fill = header_fill
            cell.font = header_font
        for rec in records[:5000]:   # cap at 5000 rows
            ws3.append([rec.get(h) for h in headers])

    # ── Sheet 4: Anomalies ────────────────────────────────────────────────────
    if anomalies:
        ws4 = wb.create_sheet("Anomalies")
        ws4.append(["ID", "日期", "区域", "产品", "金额", "Z-Score", "原因"])
        for cell in ws4[1]:
            cell.fill = PatternFill("solid", fgColor="C00000")
            cell.font = header_font
        for a in anomalies:
            ws4.append([a["id"], a["date"], a["region"], a["product"],
                         a["amount"], a["z_score"], a["reason"]])
        ws4.column_dimensions["G"].width = 60

    # ── Sheet 5: Charts ───────────────────────────────────────────────────────
    ws5 = wb.create_sheet("Charts")
    trend = kpi.get("monthly_trend", [])
    if trend:
        ws5.append(["Month", "Revenue"])
        for t in trend:
            ws5.append([t["month"], t["revenue"]])

        chart = LineChart()
        chart.title = "Monthly Revenue Trend"
        chart.style = 10
        chart.y_axis.title = "Revenue (¥)"
        chart.x_axis.title = "Month"
        data_ref = Reference(ws5, min_col=2, min_row=1, max_row=len(trend)+1)
        cats     = Reference(ws5, min_col=1, min_row=2, max_row=len(trend)+1)
        chart.add_data(data_ref, titles_from_data=True)
        chart.set_categories(cats)
        ws5.add_chart(chart, "D2")

    wb.save(out_path)
    print(f"[export_excel] Report saved → {out_path} (sheets: {[s.title for s in wb.worksheets]})")

def _build_text_report(kpi, anomalies, records):
    lines = [
        "=== Sales Analysis Report ===",
        f"Total Revenue:  ¥{kpi.get('total_revenue', 0):,.2f}",
        f"Order Count:    {kpi.get('order_count', 0)}",
        f"Avg Order:      ¥{kpi.get('avg_order_amount', 0):,.2f}",
        f"Anomalies:      {len(anomalies)}",
        "",
        "Top Products:",
    ]
    for p in kpi.get("top_products", [])[:10]:
        lines.append(f"  {p['rank']}. {p['product']}  ¥{p['revenue']:,.2f}")
    return "\n".join(lines)

if __name__ == "__main__":
    main()
