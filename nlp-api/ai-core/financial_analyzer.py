from datetime import datetime, timedelta
from collections import defaultdict
from typing import Dict, Any, List, Union


def _parse_date(s: str) -> datetime:
    try:
        return datetime.fromisoformat(s.replace("Z", "+00:00"))
    except Exception:
        return datetime.now()


def analyze_user_data(user_data: Dict[str, Any]) -> Dict[str, Any]:
    """Анализ финансов: доход, расходы, процент сбережений, цель (goal)."""
    income: float = float(user_data.get("income", 0) or 0)
    transactions: List[Dict[str, Any]] = list(user_data.get("transactions", []))
    goal_data: Union[str, Dict[str, Any]] = user_data.get("goal", "")

    cutoff = datetime.now() - timedelta(days=28)
    by_category = defaultdict(float)
    spent = 0
    earning = 0

    for t in transactions:
        amt = float(t.get("amount", 0) or 0)
        dt = _parse_date(str(t.get("date", "")))
        cat = (t.get("category") or "other").lower()
        if dt >= cutoff:
            if amt < 0:
                by_category[cat] += abs(amt)
                spent += abs(amt)
            else:
                earning += amt

    effective_income = income if income > 0 else earning
    saving_rate = round((max(effective_income - spent, 0) / effective_income) * 100, 2) if effective_income > 0 else 0.0
    disposable = max(effective_income - spent, 0)

    if saving_rate >= 30:
        weekly_pct = 0.25
    elif saving_rate >= 20:
        weekly_pct = 0.20
    elif saving_rate >= 10:
        weekly_pct = 0.15
    else:
        weekly_pct = 0.10
    weekly_suggestion = round(disposable * weekly_pct / 4.0, 2) if disposable > 0 else 0.0

    goal_title = ""
    target = 0.0
    current = 0.0
    remaining = 0.0
    weeks_to_goal = None

    if isinstance(goal_data, dict):
        goal_title = goal_data.get("title") or ""
        target = float(goal_data.get("target", 0) or 0)
        current = float(goal_data.get("current", 0) or 0)
        remaining = max(target - current, 0)
        weeks_to_goal = round(remaining / weekly_suggestion, 1) if weekly_suggestion > 0 else None
    elif isinstance(goal_data, str):
        goal_title = goal_data

    categories = sorted(
        [{"category": k, "spent": round(v, 2)} for k, v in by_category.items()],
        key=lambda x: x["spent"], reverse=True
    )

    status = "ok" if saving_rate >= 20 else ("watch" if saving_rate >= 10 else "tight")

    return {
        "income": round(effective_income, 2),
        "spent": round(spent, 2),
        "saving_rate": saving_rate,
        "weekly_suggestion": weekly_suggestion,
        "goal": {
            "title": goal_title,
            "target": target,
            "current": current,
            "remaining": remaining,
        },
        "weeks_to_goal": weeks_to_goal,
        "top_categories": categories[:5],
        "status": status,
    }
