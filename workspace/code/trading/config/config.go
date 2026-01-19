package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds all configuration for the trading service
type Config struct {
	// Database configuration
	DatabaseURL    string `envconfig:"DATABASE_URL" required:"true"`
	MaxConnections int    `envconfig:"DB_MAX_CONNECTIONS" default:"25"`
	MinConnections int    `envconfig:"DB_MIN_CONNECTIONS" default:"5"`

	// Server configuration
	Port     string `envconfig:"PORT" default:"8080"`
	LogLevel string `envconfig:"LOG_LEVEL" default:"info"`

	// Trading configuration
	ProposalTTL time.Duration `envconfig:"PROPOSAL_TTL" default:"5m"`

	// Migration configuration
	EnableMigrations bool `envconfig:"ENABLE_MIGRATIONS" default:"true"`
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Trading constants
const (
	// PayoutDivisor is used to calculate payout: payout = stake / PayoutDivisor
	// This gives approximately 1.887x stake for winning trades (50% win chance + 3% commission)
	PayoutDivisor = "0.53"

	// MinStake is the minimum allowed stake amount
	MinStake = "1.00"

	// MaxStake is the maximum allowed stake amount
	MaxStake = "1000.00"

	// SnapshotCandleCount is the number of candles in the initial proposal snapshot
	SnapshotCandleCount = 20

	// ContinuationCandleCount is the number of continuation candles generated during trade execution
	ContinuationCandleCount = 20

	// TotalCandleCount is the total number of candles stored per contract
	TotalCandleCount = 40

	// DefaultProposalTTLMinutes is the default proposal expiration time in minutes
	DefaultProposalTTLMinutes = 5
)

// ValidSeries contains all valid volatility series options
var ValidSeries = []string{"Vol50", "Vol100", "Vol200", "Vol300"}

// IsValidSeries checks if a series name is valid
func IsValidSeries(series string) bool {
	for _, s := range ValidSeries {
		if s == series {
			return true
		}
	}
	return false
}
