// Package main is the entry point for the trading service.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"trading/config"
	"trading/handlers"
	"trading/repository"
	"trading/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load configuration")
	}

	// Setup logger
	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("service", "trading").Logger()

	logger.Info().Msg("starting trading service")

	// Connect to database
	db, err := connectDB(cfg, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	// Create repository
	repo := repository.New(db)

	// Create mock services for standalone operation
	// In production, these would be injected from the main application
	accountService := &mockAccountService{}
	marketService := &mockMarketService{}

	// Create trading service
	tradingService := service.New(
		db,
		repo,
		accountService,
		marketService,
		logger,
		cfg,
	)

	// Create handlers
	handler := handlers.New(tradingService, db, logger)

	// Setup Gin router
	if cfg.LogLevel != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(requestLogger(logger))

	// Register routes
	handler.RegisterRoutes(router)

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info().Str("port", cfg.Port).Msg("HTTP server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error().Err(err).Msg("server forced to shutdown")
	}

	logger.Info().Msg("server stopped")
}

// connectDB establishes database connection with retry
func connectDB(cfg *config.Config, logger zerolog.Logger) (*sqlx.DB, error) {
	var db *sqlx.DB
	var err error

	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		db, err = sqlx.Connect("postgres", cfg.DatabaseURL)
		if err == nil {
			break
		}
		logger.Warn().
			Err(err).
			Int("attempt", i+1).
			Int("max_attempts", maxRetries).
			Msg("failed to connect to database, retrying...")
		time.Sleep(time.Duration(i+1) * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database after %d attempts: %w", maxRetries, err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxConnections)
	db.SetMaxIdleConns(cfg.MinConnections)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(30 * time.Minute)

	logger.Info().Msg("database connected")
	return db, nil
}

// requestLogger returns a Gin middleware for logging requests
func requestLogger(logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		logger.Info().
			Int("status", statusCode).
			Str("method", method).
			Str("path", path).
			Str("ip", clientIP).
			Dur("latency", latency).
			Msg("request")
	}
}

// mockAccountService is a placeholder for standalone operation
// In production, this would be replaced with the actual accounts service
type mockAccountService struct{}

func (m *mockAccountService) GetBalance(ctx context.Context, accountID string) (interface{}, error) {
	// Return a mock balance for standalone testing
	return nil, fmt.Errorf("account not found: %s", accountID)
}

func (m *mockAccountService) DebitAccount(ctx context.Context, accountID string, amount interface{}, refID string) (interface{}, error) {
	return nil, fmt.Errorf("not implemented in standalone mode")
}

func (m *mockAccountService) CreditAccount(ctx context.Context, accountID string, amount interface{}, refID string) (interface{}, error) {
	return nil, fmt.Errorf("not implemented in standalone mode")
}

func (m *mockAccountService) RecordZeroPayout(ctx context.Context, accountID string, refID string) (interface{}, error) {
	return nil, fmt.Errorf("not implemented in standalone mode")
}

// mockMarketService is a placeholder for standalone operation
// In production, this would be replaced with the actual market service
type mockMarketService struct{}

func (m *mockMarketService) GetInstrumentParams(symbol string) (*service.InstrumentParams, error) {
	// Use default params from gbm package
	return nil, nil // Will fallback to defaults
}

func (m *mockMarketService) IsInstrumentActive(symbol string) (bool, error) {
	// All default instruments are active
	return true, nil
}
