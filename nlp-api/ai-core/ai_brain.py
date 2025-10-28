"""
Smart-Savings AI BRAIN — центральный интеллект проекта.
Комбинирует точные расчёты (financial_analyzer), выявление привычек и аномалий,
модельный прогноз (predict_savings) и генеративное мышление (LLM).
"""

from llm_engine import smart_reply
from financial_analyzer import analyze_user_data
from financial_habits import detect_habits
from financial_anomalies import detect_anomalies
from prompt_builder import build_prompt
from model import predict_savings


def generate_ai_advice(user_data: dict):
    """
    Полноценный интеллектуальный анализ пользователя.
    Возвращает:
        - Чистый анализ (цифры)
        - Финансовые привычки
        - Аномалии расходов
        - Модельный прогноз (predict_savings)
        - Генеративный совет (LLM)
        - Контекстный “эмоциональный” статус
    """
    analysis = analyze_user_data(user_data)
    transactions = user_data.get("transactions", [])
    goal = analysis.get("goal", {})

    prediction = predict_savings(
        analysis["income"],
        transactions,
        goal
    )

    habits = detect_habits(transactions)
    anomalies = detect_anomalies(transactions)

    saving_rate = analysis.get("saving_rate", 0)
    mode = "summary"
    if saving_rate < 10:
        mode = "overspend"
    elif saving_rate > 30:
        mode = "investment_ready"

    base_prompt = build_prompt(analysis)
    mood = build_emotional_context(mode, analysis)
    final_prompt = (
        f"{base_prompt}\n\n{mood}\n\n"
        f"Вот привычки пользователя:\n{habits}\n\n"
        f"Вот возможные аномалии расходов:\n{anomalies}\n\n"
        "Сформулируй краткий совет из 3 пунктов, без воды, по делу:"
    )

    llm = smart_reply(final_prompt)
    advice = llm.get("reply", "").strip()

    return {
        "mode": mode,
        "analysis": analysis,
        "prediction": prediction,
        "habits": habits,
        "anomalies": anomalies,
        "ai_advice": advice,
        "prompt_used": final_prompt[-800:],  
    }


def build_emotional_context(mode: str, analysis: dict) -> str:
    """Формирует “тон” ответа ИИ в зависимости от финансового состояния."""
    if mode == "overspend":
        return (
            "Пользователь тратит слишком много. "
            "Будь мягким, но настойчивым: предложи реальные шаги, чтобы улучшить ситуацию."
        )
    elif mode == "investment_ready":
        return (
            "У пользователя отличное финансовое положение. "
            "Предложи идеи инвестиций, диверсификацию или повышение доходности."
        )
    else:
        return (
            "Пользователь держит баланс в норме. "
            "Похвали и предложи лёгкие улучшения для ускорения достижения цели."
        )
