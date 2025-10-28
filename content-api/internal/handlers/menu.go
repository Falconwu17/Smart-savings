package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type MenuItem struct {
	Name  string `json:"name"`
	Route string `json:"route"`
	Icon  string `json:"icon"`
}

type MenuResponse struct {
	Status string     `json:"status"`
	Data   []MenuItem `json:"data"`
}

func RegisterMenuRoutes(r chi.Router) {
	r.Get("/menu", GetMenu)
}

func GetMenu(w http.ResponseWriter, r *http.Request) {
	menu := []MenuItem{
		{Name: "Категории", Route: "/analysis/summary", Icon: "chart-pie"},
		{Name: "Финансовые привычки", Route: "/analysis/financial-habits", Icon: "brain"},
		{Name: "Частые платежи", Route: "/payments/recurring", Icon: "credit-card"},
		{Name: "Доп. расходы", Route: "/expenses/extra", Icon: "wallet"},
		{Name: "Цели и план", Route: "/goals", Icon: "calendar"},
	}

	if err := json.NewEncoder(w).Encode(MenuResponse{
		Status: "ok",
		Data:   menu,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
