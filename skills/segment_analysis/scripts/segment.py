#!/usr/bin/env python3
"""segment_analysis skill: Cross-tabulation of customer_tier × product_category."""
import argparse, json, os, sys
from collections import defaultdict

ROOT     = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
FILTERED = os.path.join(ROOT, "tmp", "filtered_sales.json")
OUT      = os.path.join(ROOT, "tmp", "segments.json")


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--top-n", type=int, default=5)
    args = p.parse_args()

    if not os.path.exists(FILTERED):
        print("[ERROR] filtered_sales.json not found. Run filter_data first.", file=sys.stderr)
        sys.exit(1)

    with open(FILTERED, encoding="utf-8") as f:
        data = json.load(f)
    records = data.get("records", data) if isinstance(data, dict) else data

    matrix      = defaultdict(lambda: defaultdict(float))
    tier_totals = defaultdict(float)
    cat_totals  = defaultdict(float)

    for r in records:
        tier = r.get("customer_tier", "未知")
        cat  = r.get("category",      "未知")
        amt  = r.get("amount", 0)
        matrix[tier][cat] += amt
        tier_totals[tier] += amt
        cat_totals[cat]   += amt

    total_revenue = sum(tier_totals.values())

    top_tiers = sorted(tier_totals.items(), key=lambda x: x[1], reverse=True)[:args.top_n]
    top_cats  = sorted(cat_totals.items(),  key=lambda x: x[1], reverse=True)[:args.top_n]

    result = {
        "total_revenue": round(total_revenue, 2),
        "record_count":  len(records),
        "by_customer_tier": [
            {
                "tier":      t,
                "revenue":   round(v, 2),
                "share_pct": round(v / total_revenue * 100, 1) if total_revenue else 0,
            }
            for t, v in top_tiers
        ],
        "by_category": [
            {
                "category":  c,
                "revenue":   round(v, 2),
                "share_pct": round(v / total_revenue * 100, 1) if total_revenue else 0,
            }
            for c, v in top_cats
        ],
        "cross_table": {
            tier: {
                cat: round(matrix[tier].get(cat, 0), 2)
                for cat, _ in top_cats
            }
            for tier, _ in top_tiers
        },
    }

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)

    top_tier = top_tiers[0] if top_tiers else ("N/A", 0)
    top_cat  = top_cats[0]  if top_cats  else ("N/A", 0)
    print(f"[segment_analysis] {len(records)} records analyzed")
    print(f"  Top tier    : {top_tier[0]} (¥{top_tier[1]:,.0f}, {round(top_tier[1]/total_revenue*100,1) if total_revenue else 0}%)")
    print(f"  Top category: {top_cat[0]}  (¥{top_cat[1]:,.0f}, {round(top_cat[1]/total_revenue*100,1) if total_revenue else 0}%)")
    print(f"[segment_analysis] Done → tmp/segments.json")


if __name__ == "__main__":
    main()
