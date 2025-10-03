package console

import (
	"context"

	apphttp "github.com/newbie007fx/gosca/internal/http"
	"github.com/newbie007fx/gosca/platform/config"
	"github.com/newbie007fx/gosca/platform/infrastructure"
)

// Serve starts the HTTP server for the application.
func Serve(ctx context.Context, cfg config.Config, infra infrastructure.Services) error {
	infra.Logger.Printf("HTTP server listening on %s", cfg.HTTP.ListenAddress())

	registrar := apphttp.NewRegistrar(cfg, infra)

	return infra.HTTPServer.Serve(ctx, cfg.HTTP.ListenAddress(), registrar.Register)
}
