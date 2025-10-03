package http

import (
	"github.com/newbie007fx/gosca/internal/http/handlers"
	"github.com/newbie007fx/gosca/internal/http/routes"
	"github.com/newbie007fx/gosca/platform/config"
	"github.com/newbie007fx/gosca/platform/infrastructure"
	"github.com/newbie007fx/gosca/platform/infrastructure/httpserver"
)

// Registrar builds the route tree for the HTTP application.
type Registrar struct {
	handlers handlers.Container
}

// NewRegistrar creates a router registrar with the provided dependencies.
func NewRegistrar(cfg config.Config, infra infrastructure.Services) Registrar {
	return Registrar{
		handlers: handlers.NewContainer(cfg, infra),
	}
}

// Register mounts HTTP routes into the provided router.
func (r Registrar) Register(router httpserver.Router) error {
	return routes.Register(router, r.handlers)
}
