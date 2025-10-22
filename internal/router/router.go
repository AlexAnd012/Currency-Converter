package router

import (
	"net/http"
	"time"

	"converter/internal/api/handlers"
	logs "converter/internal/logs"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New(h *handlers.Handlers) http.Handler {
	r := chi.NewRouter()

	// middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))

	// логгер
	r.Use(logs.RequestLogger(nil))

	r.Get("/healthz", h.Health)
	r.Route("/api", func(api chi.Router) {
		api.Get("/currencies", h.Currencies)
		api.Get("/convert", h.Convert)
	})
	return r
}
