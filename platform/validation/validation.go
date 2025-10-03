package validation

import (
	"fmt"

	"github.com/newbie007fx/gosca/platform/config"
)

// ValidateConfig ensures the loaded configuration is usable at runtime.
func ValidateConfig(cfg config.Config) error {
	if cfg.AppName == "" {
		return fmt.Errorf("app name must not be empty")
	}
	if cfg.HTTP.Port <= 0 || cfg.HTTP.Port > 65535 {
		return fmt.Errorf("http port must be between 1 and 65535")
	}
	return nil
}
