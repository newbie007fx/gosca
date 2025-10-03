package handlers

import (
	"net/http"

	"github.com/newbie007fx/gosca/platform/infrastructure"
)

// HealthHandler responds with application health status.
type HealthHandler struct {
	Infra infrastructure.Services
}

func (h HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := respondJSON(w, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		h.Infra.Logger.Printf("failed to write health response: %v", err)
	}
}
