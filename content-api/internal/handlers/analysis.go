package handlers

import (
	"Smart-savings/content-api/internal/ai"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type AnalysisResponse struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data"`
	Advice string      `json:"advice,omitempty"`
}

func RegisterAnalysisRoutes(r chi.Router) {
	r.Route("/analysis", func(r chi.Router) {
		r.Get("/summary", GetSummaryAnalysis)
		r.Get("/extra", GetExtraAnalysis)
		r.Get("/savings-plan", GetSavingsPlan)
	})
}

func GetSummaryAnalysis(w http.ResponseWriter, r *http.Request) {
	goal := map[string]any{"type": "summary_analysis"}

	advice, err := ai.GetAIAdvice(0, []map[string]any{}, goal)
	if err != nil {
		http.Error(w, fmt.Sprintf("LLM error: %v", err), http.StatusInternalServerError)
		return
	}

	response := AnalysisResponse{
		Status: "ok",
		Data:   advice.Analysis,
		Advice: advice.Advice,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func GetExtraAnalysis(w http.ResponseWriter, r *http.Request) {
	goal := map[string]any{"type": "extra_expenses_analysis"}

	advice, err := ai.GetAIAdvice(0, []map[string]any{}, goal)
	if err != nil {
		http.Error(w, fmt.Sprintf("LLM error: %v", err), http.StatusInternalServerError)
		return
	}

	response := AnalysisResponse{
		Status: "ok",
		Data:   advice.Analysis,
		Advice: advice.Advice,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func GetSavingsPlan(w http.ResponseWriter, r *http.Request) {
	goal := map[string]any{"type": "savings_plan_generation"}

	advice, err := ai.GetAIAdvice(0, []map[string]any{}, goal)
	if err != nil {
		http.Error(w, fmt.Sprintf("LLM error: %v", err), http.StatusInternalServerError)
		return
	}

	response := AnalysisResponse{
		Status: "ok",
		Data:   advice.Analysis,
		Advice: advice.Advice,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
