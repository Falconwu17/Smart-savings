package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type PredictResponse struct {
	Goal     map[string]any `json:"goal,omitempty"`
	Analysis map[string]any `json:"analysis"`
	Advice   string         `json:"advice"`
}

type PredictRequest struct {
	Income float64        `json:"income"`
	Spent  float64        `json:"spent"`
	Goal   map[string]any `json:"goal,omitempty"`
}

func SendToML(data PredictRequest) (*PredictResponse, error) {
	mlURL := os.Getenv("ML_API_URL")
	if mlURL == "" {
		return nil, errors.New("ML_API_URL not set")
	}

	fullURL := fmt.Sprintf("%s/ai/analyze", mlURL)

	body, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("json marshal error: %v", err)
	}

	client := &http.Client{Timeout: 120 * time.Second}

	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("request creation failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("AI service connection failed: %v", err)
	}
	defer resp.Body.Close()

	fmt.Printf("[AI REQUEST] %s took %v (status %d)\n", fullURL, time.Since(start), resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ML service returned %d: %s", resp.StatusCode, string(bodyBytes))
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result PredictResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		fmt.Printf(" JSON decode failed: %v\nRaw body:\n%s\n", err, string(bodyBytes))
		return nil, fmt.Errorf("json decode error: %v", err)
	}

	return &result, nil
}
