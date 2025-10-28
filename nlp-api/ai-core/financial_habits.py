from collections import defaultdict
from typing import List, Dict, Any

def detect_habits(transactions: List[Dict[str, Any]]):
    """
    Анализирует повторяющиеся расходы и определяет финансовые привычки.
    Возвращает список паттернов и общий совет.
    """
    freq = defaultdict(int)
    sums = defaultdict(float)

    for t in transactions:
        name = (t.get("name") or t.get("category") or "").lower()
        amount = abs(float(t.get("amount", 0)))
        if amount > 0:
            freq[name] += 1
            sums[name] += amount

    habits = []
    for k, v in freq.items():
        if v >= 3:  # три и более раза за период
            habits.append({
                "name": k,
                "times": v,
                "total": round(sums[k], 2)
            })

    if not habits:
        return {
            "habits": [],
            "ai_tip": "Вы молодец! Повторяющихся ненужных расходов не обнаружено 🎯"
        }

    # Находим категорию, которая встречается чаще всего
    top = max(habits, key=lambda x: x["total"])
    ai_tip = (
        f"Если сократить расходы на {top['name']} с {int(top['total'])} ₸ до "
        f"{int(top['total'] * 0.5)} ₸ в месяц — вы достигнете цели быстрее 💪"
    )

    return {
        "habits": habits[:5],
        "ai_tip": ai_tip
    }
