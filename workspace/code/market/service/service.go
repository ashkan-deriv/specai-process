// Package service implements business logic for the market service.
package service

import (
	"context"

	"github.com/rs/zerolog/log"
	"github.com/swipegame/market/models"
	"github.com/swipegame/market/repository"
)

// InstrumentService defines the interface for instrument operations.
// This includes both public API support and internal API for the trading module.
type InstrumentService interface {
	// Public API support
	ListInstruments(ctx context.Context, activeOnly bool) ([]models.Instrument, error)
	GetInstrument(ctx context.Context, symbol string) (*models.Instrument, error)

	// Internal API (consumed by trading module)
	GetInstrumentParams(symbol string) (*models.InstrumentParams, error)
	IsInstrumentActive(symbol string) (bool, error)
	ListActiveInstruments() ([]string, error)

	// Seed operation
	SeedInstruments(ctx context.Context, instruments []models.Instrument) error
}

// instrumentService implements InstrumentService.
type instrumentService struct {
	repo repository.InstrumentRepository
}

// NewInstrumentService creates a new instrument service.
func NewInstrumentService(repo repository.InstrumentRepository) InstrumentService {
	return &instrumentService{repo: repo}
}

// ListInstruments returns all instruments, optionally filtered by active status.
func (s *instrumentService) ListInstruments(ctx context.Context, activeOnly bool) ([]models.Instrument, error) {
	if activeOnly {
		instruments, err := s.repo.FindAllActive(ctx)
		if err != nil {
			log.Error().Err(err).Bool("activeOnly", activeOnly).Msg("failed to list active instruments")
			return nil, err
		}
		log.Debug().Int("count", len(instruments)).Bool("activeOnly", true).Msg("listed instruments")
		return instruments, nil
	}

	instruments, err := s.repo.FindAll(ctx)
	if err != nil {
		log.Error().Err(err).Bool("activeOnly", activeOnly).Msg("failed to list all instruments")
		return nil, err
	}
	log.Debug().Int("count", len(instruments)).Bool("activeOnly", false).Msg("listed instruments")
	return instruments, nil
}

// GetInstrument returns a single instrument by symbol.
// Returns ErrInstrumentNotFound if the symbol does not exist.
func (s *instrumentService) GetInstrument(ctx context.Context, symbol string) (*models.Instrument, error) {
	if symbol == "" {
		return nil, models.ErrInvalidSymbol
	}

	instrument, err := s.repo.FindBySymbol(ctx, symbol)
	if err != nil {
		log.Error().Err(err).Str("symbol", symbol).Msg("failed to get instrument")
		return nil, err
	}

	log.Debug().Str("symbol", symbol).Msg("retrieved instrument")
	return instrument, nil
}

// GetInstrumentParams returns the GBM parameters for a given instrument.
// This is part of the internal API consumed by the trading module.
func (s *instrumentService) GetInstrumentParams(symbol string) (*models.InstrumentParams, error) {
	if symbol == "" {
		return nil, models.ErrInvalidSymbol
	}

	ctx := context.Background()
	instrument, err := s.repo.FindBySymbol(ctx, symbol)
	if err != nil {
		log.Error().Err(err).Str("symbol", symbol).Msg("failed to get instrument params")
		return nil, err
	}

	params := instrument.ToParams()
	log.Debug().Str("symbol", symbol).Msg("retrieved instrument params for trading")
	return params, nil
}

// IsInstrumentActive checks if an instrument is active and available for trading.
// This is part of the internal API consumed by the trading module.
func (s *instrumentService) IsInstrumentActive(symbol string) (bool, error) {
	if symbol == "" {
		return false, models.ErrInvalidSymbol
	}

	ctx := context.Background()
	instrument, err := s.repo.FindBySymbol(ctx, symbol)
	if err != nil {
		if err == models.ErrInstrumentNotFound {
			return false, err
		}
		log.Error().Err(err).Str("symbol", symbol).Msg("failed to check instrument active status")
		return false, err
	}

	log.Debug().Str("symbol", symbol).Bool("isActive", instrument.IsActive).Msg("checked instrument active status")
	return instrument.IsActive, nil
}

// ListActiveInstruments returns a list of active instrument symbols.
// This is part of the internal API consumed by the trading module.
func (s *instrumentService) ListActiveInstruments() ([]string, error) {
	ctx := context.Background()
	instruments, err := s.repo.FindAllActive(ctx)
	if err != nil {
		log.Error().Err(err).Msg("failed to list active instrument symbols")
		return nil, err
	}

	symbols := make([]string, len(instruments))
	for i, instrument := range instruments {
		symbols[i] = instrument.Symbol
	}

	log.Debug().Int("count", len(symbols)).Msg("listed active instrument symbols for trading")
	return symbols, nil
}

// SeedInstruments inserts or updates the initial instrument data.
func (s *instrumentService) SeedInstruments(ctx context.Context, instruments []models.Instrument) error {
	if err := s.repo.UpsertMany(ctx, instruments); err != nil {
		log.Error().Err(err).Int("count", len(instruments)).Msg("failed to seed instruments")
		return err
	}

	log.Info().Int("count", len(instruments)).Msg("successfully seeded instruments")
	return nil
}
