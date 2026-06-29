package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"subscriptions/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(logger *slog.Logger, subscriptionService *service.SubscriptionService) http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(RequestLogger(logger))
	router.Use(middleware.Timeout(30 * time.Second))

	handler := NewSubscriptionHandler(logger, subscriptionService)

	router.Get("/health", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})

	router.Route("/api/v1", func(r chi.Router) {
		r.Get("/subscriptions", handler.List)
		r.Post("/subscriptions", handler.Create)
		r.Get("/subscriptions/summary", handler.CalculateTotalCost)
		r.Get("/subscriptions/{id}", handler.GetByID)
		r.Put("/subscriptions/{id}", handler.Update)
		r.Delete("/subscriptions/{id}", handler.Delete)
	})

	router.Handle("/swagger/*", http.StripPrefix("/swagger/", http.FileServer(http.Dir("./docs"))))

	return router
}
