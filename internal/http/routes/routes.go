package routes

import (
	"github.com/newbie007fx/gosca/internal/http/handlers"
	"github.com/newbie007fx/gosca/platform/infrastructure/httpserver"
)

// Register sets up the HTTP routes for the application.
func Register(router httpserver.Router, h handlers.Container) error {
	router.Get("/healthz", h.Health().ServeHTTP)

	router.Route("/api/v1", func(r httpserver.Router) {
		r.Get("/ping", h.Ping().ServeHTTP)
		r.Get("/echo/{name}", h.Echo().Handler(r))
	})

	return nil
}
