package routes

import (
	"net/http"

	"Smart-savings/nlp-api/go-service/internal/handlers"
)

func SetupRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/predict", handlers.PredictHandler)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"nlp-go"}`))
	})

	return mux
}
