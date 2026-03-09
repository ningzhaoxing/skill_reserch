#!/usr/bin/env python3
"""write_summary skill: Generate a concise text summary of sales analysis results."""
import argparse, json, os, sys

ROOT  = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
KPI_F = os.path.join(ROOT, "tmp", "kpi.json")
ANO_F = os.path.join(ROOT, "tmp", "anomalies.json")
FLT_F = os.path.join(ROOT, "tmp", "filtered_sales.json")
OUT   = os.path.join(ROOT, "output", "summary.txt")

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--lang", choices=["zh", "en"], default="zh")
    args = p.parse_args()

    if not os.path.exists(KPI_F):
        print(f"[ERROR] kpi.json not found. Run compute_kpi first.", file=sys.stderr)
        sys.exit(1)

    with open(KPI_F, encoding="utf-8") as f:
        kpi = json.load(f)
    anomalies = []
    if os.path.exists(ANO_F):
        with open(ANO_F, encoding="utf-8") as f:
            anomalies = json.load(f)

    # Build filter context
    filter_info = {}
    if os.path.exists(FLT_F):
        with open(FLT_F, encoding="utf-8") as f:
            d = json.load(f)
        if isinstance(d, dict):
            filter_info = d.get("meta", {})

    top3 = kpi.get("top_products", [])[:3]
    trend = kpi.get("monthly_trend", [])
    growth = ""
    if len(trend) >= 2:
        first, last = trend[0]["revenue"], trend[-1]["revenue"]
        if first > 0:
            pct = (last - first) / first * 100
            growth = f"+{pct:.1f}%" if pct >= 0 else f"{pct:.1f}%"

    if args.lang == "zh":
        lines = [
            "【销售数据分析摘要】",
            "",
            f"数据范围：{filter_info.get('filters', ['全量数据'])}",
            f"总收入：¥{kpi['total_revenue']:,.2f}，共 {kpi['order_count']} 笔订单，",
            f"平均订单金额：¥{kpi['avg_order_amount']:,.2f}。",
        ]
        if growth:
            lines.append(f"期间收入趋势：{growth}（首月至末月）。")
        if top3:
            top_str = "、".join(f"{p['product']}（¥{p['revenue']:,.0f}）" for p in top3)
            lines.append(f"\n收入前三产品：{top_str}。")
        if anomalies:
            top_ano = anomalies[0]
            lines.append(
                f"\n风险提示：共检测到 {len(anomalies)} 笔异常订单，"
                f"最高偏差为「{top_ano['product']}」订单（¥{top_ano['amount']:,.0f}，"
                f"Z值={top_ano['z_score']}），建议人工复核。"
            )
        else:
            lines.append("\n未发现异常订单，数据质量良好。")
        lines.append("\n建议关注头部产品的库存与供应链保障，持续优化区域销售结构。")
    else:
        lines = [
            "=== Sales Analysis Summary ===",
            "",
            f"Scope: {filter_info.get('filters', ['All data'])}",
            f"Total Revenue: ¥{kpi['total_revenue']:,.2f} across {kpi['order_count']} orders.",
            f"Average Order Value: ¥{kpi['avg_order_amount']:,.2f}.",
        ]
        if growth:
            lines.append(f"Revenue trend: {growth} (first to last month).")
        if top3:
            top_str = ", ".join(f"{p['product']} (¥{p['revenue']:,.0f})" for p in top3)
            lines.append(f"\nTop 3 products: {top_str}.")
        if anomalies:
            top_ano = anomalies[0]
            lines.append(
                f"\nAlert: {len(anomalies)} anomalous orders detected. "
                f"Highest deviation: '{top_ano['product']}' order (¥{top_ano['amount']:,.0f}, "
                f"Z={top_ano['z_score']}). Manual review recommended."
            )
        else:
            lines.append("\nNo anomalies detected. Data quality is good.")
        lines.append("\nRecommendation: Ensure supply chain stability for top products.")

    summary = "\n".join(lines)
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        f.write(summary)

    print(f"[write_summary] Summary written ({len(summary)} chars) → {OUT}")
    print("---")
    print(summary)

if __name__ == "__main__":
    main()
