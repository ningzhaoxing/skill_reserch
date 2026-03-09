#!/usr/bin/env python3
"""compute_kpi skill: Compute key performance indicators from filtered sales data."""
import argparse, json, os, sys
from collections import defaultdict

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
INP  = os.path.join(ROOT, "tmp", "filtered_sales.json")
OUT  = os.path.join(ROOT, "tmp", "kpi.json")

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--top-n", type=int, default=10)
    args = p.parse_args()

    if not os.path.exists(INP):
        print(f"[ERROR] Input not found: {INP}. Run filter_data first.", file=sys.stderr)
        sys.exit(1)

    with open(INP, encoding="utf-8") as f:
        data = json.load(f)
    records = data.get("records", data) if isinstance(data, dict) else data

    if not records:
        print("[ERROR] No records to compute KPI.", file=sys.stderr)
        sys.exit(1)

    total_revenue   = sum(r["amount"] for r in records)
    order_count     = len(records)
    avg_order       = round(total_revenue / order_count, 2) if order_count else 0

    # Top products by revenue
    prod_rev = defaultdict(float)
    prod_qty = defaultdict(int)
    for r in records:
        prod_rev[r["product"]] += r["amount"]
        prod_qty[r["product"]] += r["quantity"]
    top_products = sorted(prod_rev.items(), key=lambda x: x[1], reverse=True)[:args.top_n]

    # Regional breakdown
    region_rev = defaultdict(float)
    for r in records:
        region_rev[r["region"]] += r["amount"]
    region_breakdown = {k: round(v / total_revenue, 4) for k, v in region_rev.items()}

    # Monthly trend
    monthly = defaultdict(float)
    for r in records:
        month = r["date"][:7]   # YYYY-MM
        monthly[month] += r["amount"]
    monthly_trend = [{"month": m, "revenue": round(v, 2)} for m, v in sorted(monthly.items())]

    kpi = {
        "total_revenue":    round(total_revenue, 2),
        "order_count":      order_count,
        "avg_order_amount": avg_order,
        "top_products": [
            {"rank": i+1, "product": name, "revenue": round(rev, 2), "quantity": prod_qty[name]}
            for i, (name, rev) in enumerate(top_products)
        ],
        "region_breakdown": region_breakdown,
        "monthly_trend":    monthly_trend,
    }

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(kpi, f, ensure_ascii=False, indent=2)

    print(f"[compute_kpi] total_revenue={total_revenue:,.2f}, top_{args.top_n}_products computed → {OUT}")

if __name__ == "__main__":
    main()
