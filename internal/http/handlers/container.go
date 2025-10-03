package handlers

import (
	"github.com/newbie007fx/gosca/platform/config"
	"github.com/newbie007fx/gosca/platform/infrastructure"
)

// Container holds HTTP handler dependencies and exposes factories.
type Container struct {
	cfg   config.Config
	infra infrastructure.Services
}

// NewContainer builds a new handlers container.
func NewContainer(cfg config.Config, infra infrastructure.Services) Container {
	return Container{cfg: cfg, infra: infra}
}

// Health returns the handler implementing the health check endpoint.
func (c Container) Health() HealthHandler {
	return HealthHandler{Infra: c.infra}
}

// Ping returns the handler for the ping endpoint.
func (c Container) Ping() PingHandler {
	return PingHandler{Infra: c.infra}
}

// Echo returns the handler for the echo endpoint.
func (c Container) Echo() EchoHandler {
	return EchoHandler{Infra: c.infra}
}
