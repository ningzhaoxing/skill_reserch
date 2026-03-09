#!/usr/bin/env python3
"""compare_period skill: Compare current filtered period vs a reference period (QoQ / YoY)."""
import argparse, json, os, sqlite3, sys

ROOT     = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
DB       = os.path.join(ROOT, "data", "sales.db")
FILTERED = os.path.join(ROOT, "tmp", "filtered_sales.json")
OUT      = os.path.join(ROOT, "tmp", "comparison.json")


def fetch_period_from_db(start, end, region=None):
    conn = sqlite3.connect(DB)
    conn.row_factory = sqlite3.Row
    cur  = conn.cursor()
    sql  = "SELECT amount, product, category, customer_tier FROM sales WHERE date >= ? AND date <= ?"
    params = [start, end]
    if region:
        sql += " AND region = ?"
        params.append(region)
    cur.execute(sql, params)
    rows = [dict(r) for r in cur.fetchall()]
    conn.close()
    return rows


def compute_metrics(records):
    if not records:
        return {"total_revenue": 0, "order_count": 0, "avg_order": 0}
    total = sum(r["amount"] for r in records)
    count = len(records)
    return {
        "total_revenue": round(total, 2),
        "order_count":   count,
        "avg_order":     round(total / count, 2),
    }


def growth_pct(curr, prev):
    if prev == 0:
        return None
    return round((curr - prev) / prev * 100, 2)


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--compare-start", required=True, help="Reference period start date (YYYY-MM-DD)")
    p.add_argument("--compare-end",   required=True, help="Reference period end date (YYYY-MM-DD)")
    p.add_argument("--region",        default=None,  help="Region filter (same as filter_data, e.g. 华东)")
    args = p.parse_args()

    if not os.path.exists(FILTERED):
        print("[ERROR] filtered_sales.json not found. Run filter_data first.", file=sys.stderr)
        sys.exit(1)

    with open(FILTERED, encoding="utf-8") as f:
        data = json.load(f)
    current_records = data.get("records", data) if isinstance(data, dict) else data
    current_metrics = compute_metrics(current_records)

    ref_records = fetch_period_from_db(args.compare_start, args.compare_end, args.region)
    ref_metrics  = compute_metrics(ref_records)

    result = {
        "current": current_metrics,
        "reference": {
            "period": f"{args.compare_start} ~ {args.compare_end}",
            **ref_metrics,
        },
        "growth": {
            "revenue_pct":     growth_pct(current_metrics["total_revenue"], ref_metrics["total_revenue"]),
            "order_count_pct": growth_pct(current_metrics["order_count"],   ref_metrics["order_count"]),
            "avg_order_pct":   growth_pct(current_metrics["avg_order"],     ref_metrics["avg_order"]),
        },
    }

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)

    rev_g = result["growth"]["revenue_pct"]
    sign  = "+" if rev_g and rev_g > 0 else ""
    print(f"[compare_period] Current vs {args.compare_start}~{args.compare_end}")
    print(f"  Revenue: ¥{current_metrics['total_revenue']:>14,.0f}  vs  ¥{ref_metrics['total_revenue']:>14,.0f}  ({sign}{rev_g}%)")
    print(f"  Orders : {current_metrics['order_count']:>12,}  vs  {ref_metrics['order_count']:>12,}")
    print(f"[compare_period] Done → tmp/comparison.json")


if __name__ == "__main__":
    main()
