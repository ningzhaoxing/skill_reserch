#!/usr/bin/env python3
"""filter_data skill: Filter sales records by region, category, and min amount."""
import argparse, json, os, sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
INP  = os.path.join(ROOT, "tmp", "raw_sales.json")
OUT  = os.path.join(ROOT, "tmp", "filtered_sales.json")

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--region",     default=None)
    p.add_argument("--category",   default=None)
    p.add_argument("--min-amount", type=float, default=0)
    args = p.parse_args()

    if not os.path.exists(INP):
        print(f"[ERROR] Input not found: {INP}. Run fetch_data first.", file=sys.stderr)
        sys.exit(1)

    with open(INP, encoding="utf-8") as f:
        rows = json.load(f)

    filters_applied = []
    if args.region:
        rows = [r for r in rows if r["region"] == args.region]
        filters_applied.append(f"region={args.region}")
    if args.category:
        rows = [r for r in rows if r["category"] == args.category]
        filters_applied.append(f"category={args.category}")
    if args.min_amount > 0:
        rows = [r for r in rows if r["amount"] >= args.min_amount]
        filters_applied.append(f"min_amount={args.min_amount}")

    result = {
        "meta": {
            "record_count": len(rows),
            "filters": filters_applied
        },
        "records": rows
    }

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)

    print(f"[filter_data] {len(rows)} records after filtering {filters_applied} → {OUT}")

if __name__ == "__main__":
    main()
