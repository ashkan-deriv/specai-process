// Package config provides configuration loading for the accounts service.
package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds all configuration for the accounts service.
type Config struct {
	// Server configuration
	Port string `envconfig:"PORT" default:"8080"`

	// Database configuration
	DatabaseURL      string        `envconfig:"DATABASE_URL" required:"true"`
	DBMaxConnections int           `envconfig:"DB_MAX_CONNECTIONS" default:"25"`
	DBMinConnections int           `envconfig:"DB_MIN_CONNECTIONS" default:"5"`
	DBMaxIdleTime    time.Duration `envconfig:"DB_MAX_IDLE_TIME" default:"30m"`
	DBMaxLifetime    time.Duration `envconfig:"DB_MAX_LIFETIME" default:"1h"`

	// Migrations
	EnableMigrations bool `envconfig:"ENABLE_MIGRATIONS" default:"true"`

	// Logging
	LogLevel string `envconfig:"LOG_LEVEL" default:"info"`
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// MustLoad reads configuration and panics on error.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic("failed to load configuration: " + err.Error())
	}
	return cfg
}
