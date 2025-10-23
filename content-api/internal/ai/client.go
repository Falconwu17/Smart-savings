package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type AIResponse struct {
	Analysis struct {
		Income     float64 `json:"income"`
		Spent      float64 `json:"spent"`
		SavingRate float64 `json:"saving_rate"`
		Status     string  `json:"status"`
	} `json:"analysis"`
	Advice string `json:"advice"`
}

func GetAIAdvice(income float64, transactions []map[string]any, goal map[string]any) (*AIResponse, error) {
	nlpURL := os.Getenv("NLP_GO_URL")
	if nlpURL == "" {
		nlpURL = "http://nlp-go:8091"
	}

	payload := map[string]any{
		"income":       income,
		"transactions": transactions,
		"goal":         goal,
	}

	body, _ := json.Marshal(payload)
	client := &http.Client{Timeout: 120 * time.Second}

	resp, err := client.Post(fmt.Sprintf("%s/predict", nlpURL), "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NLP service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("NLP service error: %s", resp.Status)
	}

	var result AIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode NLP response: %v", err)
	}

	return &result, nil
}
