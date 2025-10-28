package handlers

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	"io"
	"net/http"
	"os"
	"time"
)

func RegisterUploadRoutes(r chi.Router) {
	r.Post("/uploads/pdf", UploadPDF)
}

func UploadPDF(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "не удалось получить файл", http.StatusBadRequest)
		return
	}
	defer file.Close()

	nlpURL := os.Getenv("NLP_GO_URL")
	if nlpURL == "" {
		nlpURL = "http://nlp-go:8091"
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/analyze-pdf", nlpURL), file)
	if err != nil {
		http.Error(w, "ошибка формирования запроса", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/pdf")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("ошибка запроса к nlp-go: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(respBody)
}
