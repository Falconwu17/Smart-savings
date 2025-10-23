from llm_engine import smart_reply
from financial_analyzer import analyze_user_data
from prompt_builder import build_prompt

def generate_ai_advice(user_data):
    """
    Умная логика принятия решений.
    Анализирует расходы, цели и строит подсказки через LLM.
    """
    analysis = analyze_user_data(user_data)
    prompt = build_prompt(user_data, analysis)
    response = smart_reply(prompt)

    return {
        "analysis": analysis,
        "ai_advice": response.get("reply", "")
    }
