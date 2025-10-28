from collections import defaultdict
from typing import List, Dict, Any
from datetime import datetime

def detect_anomalies(transactions: List[Dict[str, Any]]):
    """
    Сравнивает расходы по месяцам и выявляет категории с аномальным ростом (>15%).
    """
    monthly = defaultdict(lambda: defaultdict(float))

    for t in transactions:
        cat = (t.get("category") or "other").lower()
        amt = abs(float(t.get("amount", 0)))
        date_str = t.get("date") or ""
        try:
            month = datetime.fromisoformat(date_str[:10]).strftime("%B")
        except:
            month = "unknown"
        monthly[month][cat] += amt

    anomalies = []
    months = list(monthly.keys())
    if len(months) < 2:
        return []

    prev_month = months[-2]
    curr_month = months[-1]

    for cat in monthly[curr_month]:
        prev_value = monthly[prev_month].get(cat, 0)
        curr_value = monthly[curr_month][cat]
        if prev_value > 0:
            growth = ((curr_value - prev_value) / prev_value) * 100
            if growth >= 15:
                anomalies.append({
                    "category": cat,
                    "period": f"{prev_month}-{curr_month}",
                    "increase": round(growth, 1)
                })

    return anomalies[:5]
