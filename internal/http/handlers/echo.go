package handlers

import (
	"net/http"

	"github.com/newbie007fx/gosca/platform/infrastructure"
	"github.com/newbie007fx/gosca/platform/infrastructure/httpserver"
)

// EchoHandler responds with the provided path parameter.
type EchoHandler struct {
	Infra infrastructure.Services
}

func (h EchoHandler) Handler(router httpserver.Router) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := router.Param(r, "name")
		h.Infra.Logger.Printf("echo endpoint hit for name=%s", name)
		if err := respondJSON(w, http.StatusOK, map[string]string{"echo": name}); err != nil {
			h.Infra.Logger.Printf("failed to write echo response: %v", err)
		}
	}
}
