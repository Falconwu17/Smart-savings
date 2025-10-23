package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"Smart-savings/content-api/internal/models"
	"Smart-savings/content-api/internal/repo"
	"github.com/go-chi/chi/v5"
)

func GetGoalsByUser(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.Atoi(r.URL.Query().Get("user_id"))
	goals, err := repo.GetGoalsByUser(userID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(goals)
}

func CreateGoal(w http.ResponseWriter, r *http.Request) {
	var g models.Goal
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if err := repo.CreateGoal(&g); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func UpdateGoalAmount(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var body struct {
		Amount float64 `json:"current_amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if err := repo.UpdateGoalAmount(id, body.Amount); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(200)
}
func DeleteGoal(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := repo.DeleteGoal(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
}
