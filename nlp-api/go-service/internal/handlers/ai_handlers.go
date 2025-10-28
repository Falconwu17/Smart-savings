package handlers

import (
	"Smart-savings/nlp-api/go-service/internal/client"
	"Smart-savings/nlp-api/go-service/internal/utils"
	"encoding/json"
	"net/http"
)

func PredictHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload client.PredictRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	utils.LogInfo("→ Predict request received")

	resp, err := client.SendToML(payload)
	if err != nil {
		utils.LogError("ML service unavailable: " + err.Error())
		http.Error(w, "AI service temporarily unavailable", http.StatusBadGateway)
		return
	}
	if resp == nil {
		utils.LogError("Empty response from ML service")
		http.Error(w, "Empty AI response", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		utils.LogError("Failed to encode JSON response: " + err.Error())
		http.Error(w, "Internal encoding error", http.StatusInternalServerError)
		return
	}
}
