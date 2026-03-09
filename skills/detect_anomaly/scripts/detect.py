#!/usr/bin/env python3
"""detect_anomaly skill: Detect anomalous orders using the 3-sigma rule."""
import argparse, json, math, os, sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../.."))
INP  = os.path.join(ROOT, "tmp", "filtered_sales.json")
OUT  = os.path.join(ROOT, "tmp", "anomalies.json")

def mean_std(values):
    n   = len(values)
    mu  = sum(values) / n
    std = math.sqrt(sum((v - mu) ** 2 for v in values) / n)
    return mu, std

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--sigma", type=float, default=3.0)
    args = p.parse_args()

    if not os.path.exists(INP):
        print(f"[ERROR] Input not found: {INP}. Run filter_data first.", file=sys.stderr)
        sys.exit(1)

    with open(INP, encoding="utf-8") as f:
        data = json.load(f)
    records = data.get("records", data) if isinstance(data, dict) else data

    amounts = [r["amount"] for r in records]
    if len(amounts) < 2:
        print("[WARN] Not enough records for anomaly detection.")
        json.dump([], open(OUT, "w"))
        return

    mu, std = mean_std(amounts)
    threshold = args.sigma * std

    anomalies = []
    for r in records:
        z = abs(r["amount"] - mu) / std if std > 0 else 0
        if z > args.sigma:
            anomalies.append({
                "id":       r["id"],
                "date":     r["date"],
                "region":   r["region"],
                "product":  r["product"],
                "category": r["category"],
                "amount":   r["amount"],
                "z_score":  round(z, 2),
                "reason":   f"amount={r['amount']:,.0f} exceeds mean±{args.sigma}σ (mean={mu:,.0f}, std={std:,.0f})"
            })

    anomalies.sort(key=lambda x: x["z_score"], reverse=True)

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(anomalies, f, ensure_ascii=False, indent=2)

    print(f"[detect_anomaly] Found {len(anomalies)} anomalies (σ={args.sigma}, mean={mu:,.0f}, std={std:,.0f}) → {OUT}")

if __name__ == "__main__":
    main()
