from fastapi import FastAPI, Body, UploadFile, File, Form
from llm_engine import smart_reply
from financial_analyzer import analyze_user_data
from prompt_builder import build_prompt
from ai_brain import generate_ai_advice
import fitz
import traceback

app = FastAPI(title="Smart Savings AI (Ollama)", version="2.0")

@app.post("/ai/analysis/categories")
def ai_categories(user_data: dict = Body(...)):
    analysis = analyze_user_data(user_data)
    return {"categories": analysis.get("top_categories", [])}


@app.post("/ai/analysis/habits")
def ai_habits(user_data: dict = Body(...)):
    from financial_habits import detect_habits
    return {"habits": detect_habits(user_data.get("transactions", []))}


@app.post("/ai/analysis/anomalies")
def ai_anomalies(user_data: dict = Body(...)):
    from financial_anomalies import detect_anomalies
    return {"anomalies": detect_anomalies(user_data.get("transactions", []))}


@app.post("/ai/plan")
def ai_plan(user_data: dict = Body(...)):
    from model import predict_savings
    goal = user_data.get("goal", {})
    return {"plan": predict_savings(user_data.get("income", 0), user_data.get("transactions", []), goal)}

@app.post("/ai/respond")
def ai_respond(prompt: str = Body(..., embed=True)):
    return smart_reply(prompt)

@app.post("/ai/brain")
def ai_brain_endpoint(user_data: dict = Body(...)):
    return generate_ai_advice(user_data)

@app.post("/ai/analyze")
def ai_analyze(user_data: dict = Body(...)):
    """Анализирует пользовательские финансовые данные."""
    try:
        analysis = analyze_user_data(user_data)
        prompt = build_prompt(analysis)
        llm = smart_reply(prompt)
        advice = llm["reply"] if isinstance(llm, dict) else str(llm)

        return {
            "goal": analysis.get("goal"),
            "analysis": analysis,
            "advice": advice,
            "prompt_used": prompt[-800:],
        }

    except Exception as e:
        print("❌ ERROR in /ai/analyze:\n", traceback.format_exc())
        return {"error": str(e)}


@app.post("/ai/analyze-pdf")
async def ai_analyze_pdf(file: UploadFile = File(...)):
    """Извлекает текст из PDF, оценивает суммы и даёт краткий совет."""
    try:
        raw = await file.read()
        pdf = fitz.open(stream=raw, filetype="pdf")
        text = ""
        for page in pdf:
            text += page.get_text("text") + "\n"
        if not text.strip():
            return {"error": "Не удалось извлечь текст из PDF"}

        import re
        nums = [x.replace(" ", "") for x in re.findall(r"\d[\d\s.,]*", text)]
        amounts = []
        for x in nums:
            y = x.replace(" ", "")
            if y.count(",") and y.count("."):
                if y.rfind(".") > y.rfind(","):
                    y = y.replace(",", "")
                else:
                    y = y.replace(".", "").replace(",", ".")
            else:
                y = y.replace(",", ".")
            try:
                amounts.append(float(y))
            except:
                pass

        total = round(sum(amounts), 2) if amounts else 0.0
        avg = round(sum(amounts) / len(amounts), 2) if amounts else 0.0

        llm = smart_reply(
            f"Проанализируй банковскую выписку:\n{text[:2000]}\n"
            f"Общая сумма чисел: {total}; среднее значение: {avg}; найдено: {len(amounts)}.\n"
            "Дай два совета по экономии и предложи безопасную еженедельную сумму для накоплений."
        )
        advice = llm["reply"] if isinstance(llm, dict) else str(llm)

        return {
            "file_name": file.filename,
            "numbers_found": len(amounts),
            "total_sum": total,
            "average": avg,
            "advice": advice,
        }

    except Exception as e:
        print("❌ ERROR in /ai/analyze-pdf:\n", traceback.format_exc())
        return {"error": str(e)}

@app.post("/ai/brain-pdf")
async def ai_brain_pdf(file: UploadFile = File(...), goal: str = Form(...)):
    """
    Новый endpoint — объединяет PDF-анализ и цель.
    """
    try:
        import fitz, re
        from ai_brain import generate_ai_advice

        raw = await file.read()
        pdf = fitz.open(stream=raw, filetype="pdf")
        text = "\n".join([page.get_text("text") for page in pdf])

        nums = [x.replace(" ", "") for x in re.findall(r"\d[\d\s.,]*", text)]
        amounts = []
        for x in nums:
            y = x.replace(" ", "").replace(",", ".")
            try:
                amounts.append(float(y))
            except:
                pass

        total = round(sum(amounts), 2)
        avg = round(sum(amounts) / len(amounts), 2) if amounts else 0

        fake_transactions = [
            {"amount": -a, "category": "прочее", "date": "2025-10-27"} for a in amounts[:50]
        ]

        user_data = {
            "income": avg * 30,
            "goal": {"title": goal, "target": total * 0.2, "current": 0},
        }

        result = generate_ai_advice(user_data)

        return {
            "file_name": file.filename,
            "goal": goal,
            "numbers_found": len(amounts),
            "total_sum": total,
            "average": avg,
            "ai_result": result,
        }

    except Exception as e:
        import traceback
        print(" ERROR in /ai/brain-pdf:\n", traceback.format_exc())
        return {"error": str(e)}

@app.get("/health")
def health():
    return {"status": "ok", "engine": "Ollama"}


if __name__ == "__main__":
    import uvicorn
    uvicorn.run("app:app", host="0.0.0.0", port=8090)
