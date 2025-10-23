import numpy as np

def predict_savings(income: float, transactions: list, goal: dict):
    avg_expense = np.mean([abs(t["amount"]) for t in transactions]) if transactions else 0
    free_funds = max(0, income - avg_expense)
    recommended = round(free_funds * 0.25, 2)
    remaining = max(0, goal["target"] - goal.get("current", 0))
    weeks_needed = int(remaining / recommended) if recommended > 0 else None
    confidence = round(0.8 + (0.2 * np.random.random()), 2)
    return {
        "recommended_weekly_saving": recommended,
        "weeks_needed": weeks_needed,
        "confidence": confidence,
    }
