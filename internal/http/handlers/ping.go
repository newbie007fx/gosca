package handlers

import (
	"net/http"

	"github.com/newbie007fx/gosca/platform/infrastructure"
)

// PingHandler responds with a static message confirming service availability.
type PingHandler struct {
	Infra infrastructure.Services
}

func (h PingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.Infra.Logger.Printf("ping endpoint hit from %s", r.RemoteAddr)
	if err := respondJSON(w, http.StatusOK, map[string]string{"message": "hello from gosca"}); err != nil {
		h.Infra.Logger.Printf("failed to write ping response: %v", err)
	}
}
