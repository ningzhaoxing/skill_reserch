#!/usr/bin/env python3
"""fetch_data skill: Query raw sales data from SQLite."""
import argparse, json, os, sqlite3, sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
DB   = os.path.join(ROOT, "data", "sales.db")
OUT  = os.path.join(ROOT, "tmp", "raw_sales.json")

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--start", default="2024-01-01")
    p.add_argument("--end",   default="2024-12-31")
    args = p.parse_args()

    if not os.path.exists(DB):
        print(f"[ERROR] Database not found: {DB}", file=sys.stderr)
        sys.exit(1)

    conn = sqlite3.connect(DB)
    conn.row_factory = sqlite3.Row
    cur  = conn.cursor()
    cur.execute(
        "SELECT * FROM sales WHERE date >= ? AND date <= ? ORDER BY date",
        (args.start, args.end)
    )
    rows = [dict(r) for r in cur.fetchall()]
    conn.close()

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(rows, f, ensure_ascii=False, indent=2)

    print(f"[fetch_data] Fetched {len(rows)} records ({args.start} ~ {args.end}) → {OUT}")

if __name__ == "__main__":
    main()
