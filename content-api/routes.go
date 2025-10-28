package contentapi

import (
	"Smart-savings/content-api/internal/handlers"
	"github.com/go-chi/chi/v5"
)

func SetupRoutes(r *chi.Mux) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/", handlers.GetAllUsers)
		r.Get("/{id}", handlers.GetUserByID)
		r.Post("/", handlers.CreateUser)
		r.Put("/{id}", handlers.UpdateUserIncome)
		r.Delete("/{id}", handlers.DeleteUser)
	})

	r.Route("/transactions", func(r chi.Router) {
		r.Get("/", handlers.GetTransactionsByUser)
		r.Post("/", handlers.CreateTransaction)
		r.Delete("/{id}", handlers.DeleteTransaction)
	})

	r.Route("/goals", func(r chi.Router) {
		r.Get("/", handlers.GetGoalsByUser)
		r.Post("/", handlers.CreateGoal)
		r.Put("/{id}", handlers.UpdateGoalAmount)
		r.Delete("/{id}", handlers.DeleteGoal)
	})
	r.Route("/ai", func(r chi.Router) {
		r.Post("/recommendation", handlers.GetAIRecommendation)
	})

}

func RegisterRoutes(r chi.Router) {
	r.Route("/api", func(api chi.Router) {
		handlers.RegisterMenuRoutes(api)
		handlers.RegisterUploadRoutes(api)
		handlers.RegisterAnalysisRoutes(api)
		handlers.RegisterGoalRoutes(api)
		handlers.RegisterTransactionRoutes(api)
		handlers.RegisterPaymentRoutes(api)
		handlers.RegisterExpenseRoutes(api)
	})
}
