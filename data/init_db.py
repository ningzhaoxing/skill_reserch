#!/usr/bin/env python3
"""
初始化 SQLite 销售数据库，生成 2023 + 2024 两年 mock 销售记录（各含异常订单）。
运行方式: python3 data/init_db.py
"""
import sqlite3, random, os
from datetime import date, timedelta

DB_PATH = os.path.join(os.path.dirname(__file__), "sales.db")

REGIONS        = ["华东", "华南", "华北", "华西"]
CATEGORIES     = ["电子", "服装", "食品", "家居", "体育"]
CUSTOMER_TIERS = ["VIP", "高级", "普通"]
PRODUCTS       = {
    "电子": ["智能手机A", "平板电脑B", "笔记本C", "耳机D", "智能手表E"],
    "服装": ["夹克F", "T恤G", "裤子H", "外套I", "鞋子J"],
    "食品": ["坚果礼盒K", "茶叶L", "咖啡M", "零食N", "蜂蜜O"],
    "家居": ["床品P", "收纳箱Q", "台灯R", "窗帘S", "地毯T"],
    "体育": ["跑步鞋U", "瑜伽垫V", "哑铃W", "运动背包X", "骑行头盔Y"],
}

# VIP 客户占比较少但金额较大
TIER_WEIGHTS = {"VIP": 0.10, "高级": 0.30, "普通": 0.60}
TIER_AMOUNT_SCALE = {"VIP": 2.5, "高级": 1.5, "普通": 1.0}

def random_date(start, end):
    return start + timedelta(days=random.randint(0, (end - start).days))

def make_rows(year, n_normal, n_anomaly, amount_mean=5200, amount_std=1800):
    """生成指定年份的 mock 销售记录。"""
    start = date(year, 1, 1)
    end   = date(year, 12, 31)
    rows  = []

    tier_list = random.choices(
        list(TIER_WEIGHTS.keys()),
        weights=list(TIER_WEIGHTS.values()),
        k=n_normal
    )

    for tier in tier_list:
        cat   = random.choice(CATEGORIES)
        prod  = random.choice(PRODUCTS[cat])
        qty   = random.randint(1, 20)
        scale = TIER_AMOUNT_SCALE[tier]
        amt   = max(100.0, round(random.gauss(amount_mean * scale, amount_std * scale) * qty / 5, 2))
        rows.append((
            str(random_date(start, end)),
            random.choice(REGIONS),
            prod, cat, amt, qty,
            f"CUST{random.randint(1000, 9999)}",
            tier,
        ))

    for _ in range(n_anomaly):
        cat   = random.choice(CATEGORIES)
        prod  = random.choice(PRODUCTS[cat])
        qty   = random.randint(1, 5)
        amt   = round(random.uniform(60000, 150000), 2)
        rows.append((
            str(random_date(start, end)),
            random.choice(REGIONS),
            prod, cat, amt, qty,
            f"CUST{random.randint(1000, 9999)}",
            random.choice(CUSTOMER_TIERS),
        ))

    random.shuffle(rows)
    return rows

def main():
    conn = sqlite3.connect(DB_PATH)
    cur  = conn.cursor()
    cur.execute("DROP TABLE IF EXISTS sales")
    cur.execute("""
        CREATE TABLE sales (
            id            INTEGER PRIMARY KEY AUTOINCREMENT,
            date          TEXT    NOT NULL,
            region        TEXT    NOT NULL,
            product       TEXT    NOT NULL,
            category      TEXT    NOT NULL,
            amount        REAL    NOT NULL,
            quantity      INTEGER NOT NULL,
            customer_id   TEXT    NOT NULL,
            customer_tier TEXT    NOT NULL
        )
    """)

    # 2023 年：基准年，amount_mean 略低（模拟增长趋势）
    rows_2023 = make_rows(2023, n_normal=9950, n_anomaly=50, amount_mean=4500, amount_std=1600)
    # 2024 年：同等规模，amount_mean 稍高
    rows_2024 = make_rows(2024, n_normal=9950, n_anomaly=50, amount_mean=5200, amount_std=1800)

    all_rows = rows_2023 + rows_2024
    cur.executemany(
        "INSERT INTO sales (date,region,product,category,amount,quantity,customer_id,customer_tier) "
        "VALUES (?,?,?,?,?,?,?,?)",
        all_rows,
    )
    conn.commit()
    conn.close()

    total = len(all_rows)
    print(f"[init_db] Done. {total} records written to {DB_PATH}")
    print(f"          2023: {len(rows_2023)} rows  |  2024: {len(rows_2024)} rows")
    print(f"          customer_tier: VIP / 高级 / 普通")

if __name__ == "__main__":
    main()
