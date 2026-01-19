// Package config provides configuration management for the market service.
package config

import (
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
)

// Config holds all configuration for the market service.
type Config struct {
	// Port is the HTTP server port
	Port int `envconfig:"PORT" default:"8080"`

	// DatabaseURL is the PostgreSQL connection string
	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`

	// LogLevel sets the logging verbosity (debug, info, warn, error)
	LogLevel string `envconfig:"LOG_LEVEL" default:"info"`

	// Environment indicates the deployment environment (development, staging, production)
	Environment string `envconfig:"ENVIRONMENT" default:"development"`
}

// Load loads configuration from environment variables.
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		log.Error().Err(err).Msg("failed to load configuration from environment")
		return nil, err
	}

	log.Info().
		Int("port", cfg.Port).
		Str("logLevel", cfg.LogLevel).
		Str("environment", cfg.Environment).
		Msg("configuration loaded")

	return &cfg, nil
}
