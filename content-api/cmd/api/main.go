package main

import (
	contentapi "Smart-savings/content-api"
	"Smart-savings/content-api/internal/db"
	"fmt"
	"github.com/go-chi/chi/v5"
	"net/http"
)

func main() {
	db.InitDB()
	r := chi.NewRouter()
	contentapi.SetupRoutes(r)
	contentapi.RegisterRoutes(r)
	fmt.Println("🚀 Smart-Savings API запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Println("❌ Ошибка сервера:", err)
	}
}
