from typing import Dict, Any

def build_prompt(analysis: Dict[str, Any]) -> str:
    goal = analysis.get("goal", {})
    cats = analysis.get("top_categories", [])
    cats_str = ", ".join([f"{c['category']}: {c['spent']}₸" for c in cats]) or "—"

    return f"""
Ты — финансовый ассистент банка. Дай короткий (до 3 предложений) совет пользователю на основе данных.
Сконцентрируйся на размере еженедельного отложения и 1–2 конкретных подсказках по оптимизации расходов.

Доход (28д): {analysis['income']} ₸
Расходы (28д): {analysis['spent']} ₸
Ставка сбережений: {analysis['saving_rate']}%
Рекомендовано откладывать еженедельно: {analysis['weekly_suggestion']} ₸

Цель: {goal.get('title') or '—'} (цель: {goal.get('target', 0)} ₸, сейчас: {goal.get('current', 0)} ₸)
Оставшееся: {goal.get('remaining', 0)} ₸; недель до цели: {analysis.get('weeks_to_goal') or '—'}

Топ категорий расходов: {cats_str}
"""
