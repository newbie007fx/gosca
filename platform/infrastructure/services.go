package infrastructure

import (
	"fmt"
	"log"
	"os"

	"github.com/newbie007fx/gosca/platform/config"
	"github.com/newbie007fx/gosca/platform/infrastructure/httpserver"
)

// Logger defines the logging capabilities commands rely on.
type Logger interface {
	Printf(format string, v ...any)
}

// Services groups infrastructure dependencies that commands may need.
type Services struct {
	Logger     Logger
	HTTPServer httpserver.Server
}

// NewServices constructs infrastructure services from configuration.
func NewServices(cfg config.Config) (Services, error) {
	prefix := fmt.Sprintf("[%s] ", cfg.AppName)
	logger := log.New(os.Stdout, prefix, log.LstdFlags)

	return Services{
		Logger:     logger,
		HTTPServer: httpserver.NewChiServer(),
	}, nil
}
