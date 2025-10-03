package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config aggregates runtime configuration for the application.
type Config struct {
	AppName string     `yaml:"appName"`
	HTTP    HTTPConfig `yaml:"http"`
}

// HTTPConfig defines HTTP server configuration.
type HTTPConfig struct {
	Port int `yaml:"port"`
}

// ListenAddress returns the address the HTTP server should bind to.
func (h HTTPConfig) ListenAddress() string {
	return fmt.Sprintf(":%d", h.Port)
}

// Load reads configuration from the provided YAML file path.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	applyDefaults(&cfg)

	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.AppName == "" {
		cfg.AppName = "gosca-app"
	}
	if cfg.HTTP.Port == 0 {
		cfg.HTTP.Port = 8080
	}
}
