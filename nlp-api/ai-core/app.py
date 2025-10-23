from fastapi import FastAPI, Body, UploadFile, File
from llm_engine import smart_reply
from financial_analyzer import analyze_user_data
from prompt_builder import build_prompt
import fitz  # PyMuPDF

app = FastAPI(title="Smart Savings AI (Ollama)", version="2.0")


@app.post("/ai/respond")
def ai_respond(prompt: str = Body(..., embed=True)):
    return smart_reply(prompt)


@app.post("/ai/analyze")
def ai_analyze(user_data: dict = Body(...)):
    analysis = analyze_user_data(user_data)
    prompt = build_prompt(analysis)
    llm = smart_reply(prompt)

    return {
        "analysis": analysis,
        "advice": llm.get("reply"),
        "prompt_used": prompt[-800:],  # кусочек промпта для отладки
    }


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

        # Ищем все числа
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

        return {
            "file_name": file.filename,
            "numbers_found": len(amounts),
            "total_sum": total,
            "average": avg,
            "advice": llm.get('reply'),
        }

    except Exception as e:
        return {"error": str(e)}


@app.get("/health")
def health():
    return {"status": "ok", "engine": "Ollama"}


if __name__ == "__main__":
    import uvicorn
    uvicorn.run("app:app", host="0.0.0.0", port=8090)
