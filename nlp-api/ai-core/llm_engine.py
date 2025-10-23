import os
import requests

OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
GEN_MODEL = os.getenv("GEN_MODEL", "qwen2.5:3b-instruct-q4_0")

def smart_reply(prompt: str):
    print("\n PROMPT SENT TO OLLAMA:\n", prompt, "\n")
    resp = requests.post(f"{OLLAMA_HOST}/api/generate", json={
        "model": GEN_MODEL,
        "prompt": prompt,
        "stream": False
    })
    print(" STATUS:", resp.status_code)
    print(" RAW RESPONSE:", resp.text)
    data = resp.json()
    return {"reply": data.get("response", "").strip()}
