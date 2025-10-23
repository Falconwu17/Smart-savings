package handlers

import (
	"encoding/json"
	"net/http"

	"Smart-savings/content-api/internal/ai"
)

func GetAIRecommendation(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Income       float64          `json:"income"`
		Transactions []map[string]any `json:"transactions"`
		Goal         map[string]any   `json:"goal"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	resp, err := ai.GetAIAdvice(payload.Income, payload.Transactions, payload.Goal)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
