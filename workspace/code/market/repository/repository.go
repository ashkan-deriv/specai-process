// Package repository implements database operations for the market service.
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"github.com/swipegame/market/models"
)

// InstrumentRepository defines the interface for instrument database operations.
type InstrumentRepository interface {
	// FindAll returns all instruments.
	FindAll(ctx context.Context) ([]models.Instrument, error)

	// FindAllActive returns only active instruments.
	FindAllActive(ctx context.Context) ([]models.Instrument, error)

	// FindBySymbol returns an instrument by its symbol.
	FindBySymbol(ctx context.Context, symbol string) (*models.Instrument, error)

	// Exists checks if an instrument with the given symbol exists.
	Exists(ctx context.Context, symbol string) (bool, error)

	// UpsertMany inserts or updates multiple instruments (for seeding).
	UpsertMany(ctx context.Context, instruments []models.Instrument) error
}

// instrumentRepository implements InstrumentRepository using sqlx.
type instrumentRepository struct {
	db *sqlx.DB
}

// NewInstrumentRepository creates a new instrument repository.
func NewInstrumentRepository(db *sqlx.DB) InstrumentRepository {
	return &instrumentRepository{db: db}
}

// FindAll returns all instruments ordered by symbol.
func (r *instrumentRepository) FindAll(ctx context.Context) ([]models.Instrument, error) {
	const query = `
		SELECT symbol, name, description, volatility, initial_value, interest_rate,
		       quanto_drift, precision, is_active, is_default
		FROM instruments
		ORDER BY symbol
	`

	var instruments []models.Instrument
	if err := r.db.SelectContext(ctx, &instruments, query); err != nil {
		log.Error().Err(err).Msg("failed to fetch all instruments")
		return nil, err
	}

	return instruments, nil
}

// FindAllActive returns only active instruments ordered by symbol.
func (r *instrumentRepository) FindAllActive(ctx context.Context) ([]models.Instrument, error) {
	const query = `
		SELECT symbol, name, description, volatility, initial_value, interest_rate,
		       quanto_drift, precision, is_active, is_default
		FROM instruments
		WHERE is_active = true
		ORDER BY symbol
	`

	var instruments []models.Instrument
	if err := r.db.SelectContext(ctx, &instruments, query); err != nil {
		log.Error().Err(err).Msg("failed to fetch active instruments")
		return nil, err
	}

	return instruments, nil
}

// FindBySymbol returns an instrument by its symbol.
// Returns ErrInstrumentNotFound if the symbol does not exist.
func (r *instrumentRepository) FindBySymbol(ctx context.Context, symbol string) (*models.Instrument, error) {
	const query = `
		SELECT symbol, name, description, volatility, initial_value, interest_rate,
		       quanto_drift, precision, is_active, is_default
		FROM instruments
		WHERE symbol = $1
	`

	var instrument models.Instrument
	if err := r.db.GetContext(ctx, &instrument, query, symbol); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrInstrumentNotFound
		}
		log.Error().Err(err).Str("symbol", symbol).Msg("failed to fetch instrument by symbol")
		return nil, err
	}

	return &instrument, nil
}

// Exists checks if an instrument with the given symbol exists.
func (r *instrumentRepository) Exists(ctx context.Context, symbol string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM instruments WHERE symbol = $1)`

	var exists bool
	if err := r.db.GetContext(ctx, &exists, query, symbol); err != nil {
		log.Error().Err(err).Str("symbol", symbol).Msg("failed to check instrument existence")
		return false, err
	}

	return exists, nil
}

// UpsertMany inserts or updates multiple instruments using ON CONFLICT.
// This is used for seeding the initial instrument data.
func (r *instrumentRepository) UpsertMany(ctx context.Context, instruments []models.Instrument) error {
	const query = `
		INSERT INTO instruments (
			symbol, name, description, volatility, initial_value, interest_rate,
			quanto_drift, precision, is_active, is_default
		) VALUES (
			:symbol, :name, :description, :volatility, :initial_value, :interest_rate,
			:quanto_drift, :precision, :is_active, :is_default
		)
		ON CONFLICT (symbol) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			volatility = EXCLUDED.volatility,
			initial_value = EXCLUDED.initial_value,
			interest_rate = EXCLUDED.interest_rate,
			quanto_drift = EXCLUDED.quanto_drift,
			precision = EXCLUDED.precision,
			is_active = EXCLUDED.is_active,
			is_default = EXCLUDED.is_default,
			updated_at = NOW()
	`

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("failed to begin transaction for upsert")
		return err
	}
	defer tx.Rollback()

	for _, instrument := range instruments {
		if _, err := tx.NamedExecContext(ctx, query, instrument); err != nil {
			log.Error().Err(err).Str("symbol", instrument.Symbol).Msg("failed to upsert instrument")
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Msg("failed to commit upsert transaction")
		return err
	}

	log.Info().Int("count", len(instruments)).Msg("successfully upserted instruments")
	return nil
}
