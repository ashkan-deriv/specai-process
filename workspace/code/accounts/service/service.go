// Package service provides business logic for the accounts service.
package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
	"github.com/swipegame/accounts/models"
	"github.com/swipegame/accounts/repository"
)

// MaxAmount is the maximum allowed amount for a single operation.
var MaxAmount = decimal.NewFromInt(1000000)

// ValidCurrencies is the list of supported ISO 4217 currency codes.
var ValidCurrencies = map[string]bool{
	"USD": true, "EUR": true, "GBP": true, "AUD": true, "CAD": true,
	"CHF": true, "JPY": true, "NZD": true, "SGD": true, "HKD": true,
}

// MaxExternalIDLength is the maximum length for external_id.
const MaxExternalIDLength = 100

// AccountService defines the interface for account business operations.
type AccountService interface {
	// Public API
	CreateAccount(ctx context.Context, currency string, externalID *string) (*models.Account, error)
	GetAccount(ctx context.Context, accountID string) (*models.Account, error)
	Deposit(ctx context.Context, accountID string, amount decimal.Decimal, idempotencyKey string) (*models.Transaction, error)
	Withdraw(ctx context.Context, accountID string, amount decimal.Decimal, idempotencyKey string) (*models.Transaction, error)

	// Internal API (for trading module)
	GetBalance(ctx context.Context, accountID string) (decimal.Decimal, error)
	DebitAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (*models.Transaction, error)
	CreditAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (*models.Transaction, error)
	RecordZeroPayout(ctx context.Context, accountID string, refID string) (*models.Transaction, error)
}

// service implements AccountService.
type service struct {
	repo   repository.AccountRepository
	logger zerolog.Logger
}

// New creates a new AccountService instance.
func New(repo repository.AccountRepository, logger zerolog.Logger) AccountService {
	return &service{
		repo:   repo,
		logger: logger.With().Str("component", "service").Logger(),
	}
}

// generateAccountID creates a new SW-prefixed account ID.
func (s *service) generateAccountID(ctx context.Context) (string, error) {
	seq, err := s.repo.GetNextID(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get next ID: %w", err)
	}
	return fmt.Sprintf("SW%d", seq), nil
}

// generateTransactionID creates a new transaction ID.
func (s *service) generateTransactionID() string {
	id := uuid.New().String()
	// Take first 6 chars of UUID for shorter ID
	short := strings.ToUpper(strings.ReplaceAll(id[:8], "-", ""))
	return fmt.Sprintf("TXN-AC-%s", short)
}

// validateCurrency checks if the currency code is valid.
func (s *service) validateCurrency(currency string) error {
	currency = strings.ToUpper(currency)
	if len(currency) != 3 {
		return models.ErrInvalidCurrency
	}
	if !ValidCurrencies[currency] {
		return models.ErrInvalidCurrency
	}
	return nil
}

// validateAmount checks if the amount is valid for operations.
func (s *service) validateAmount(amount decimal.Decimal) error {
	if amount.LessThanOrEqual(decimal.Zero) {
		return models.ErrAmountNonPositive
	}
	if amount.GreaterThan(MaxAmount) {
		return models.ErrAmountTooLarge
	}
	// Check for max 2 decimal places
	if amount.Exponent() < -2 {
		return models.ErrInvalidAmount
	}
	return nil
}

// validateIdempotencyKey checks if the idempotency key is a valid UUID.
func (s *service) validateIdempotencyKey(key string) error {
	if _, err := uuid.Parse(key); err != nil {
		return models.ErrInvalidIdempotencyKey
	}
	return nil
}

// validateExternalID checks if the external ID meets length requirements.
func (s *service) validateExternalID(externalID *string) error {
	if externalID != nil && len(*externalID) > MaxExternalIDLength {
		return models.ErrExternalIDTooLong
	}
	return nil
}

// withRetry executes a function with retry for serialization conflicts.
func (s *service) withRetry(ctx context.Context, fn func() error) error {
	maxRetries := 3
	for attempt := 0; attempt < maxRetries; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}
		if !isSerializationError(err) {
			return err
		}
		s.logger.Warn().
			Int("attempt", attempt+1).
			Msg("serialization conflict, retrying")
		// Exponential backoff: 10ms, 20ms, 40ms
		time.Sleep(time.Duration(10<<attempt) * time.Millisecond)
	}
	return models.ErrMaxRetriesExceeded
}

// isSerializationError checks if the error is a PostgreSQL serialization failure.
func isSerializationError(err error) bool {
	if pqErr, ok := err.(*pq.Error); ok {
		// 40001 is the PostgreSQL error code for serialization_failure
		return pqErr.Code == "40001"
	}
	return false
}

// CreateAccount creates a new trading account.
func (s *service) CreateAccount(ctx context.Context, currency string, externalID *string) (*models.Account, error) {
	// Validate inputs
	currency = strings.ToUpper(currency)
	if err := s.validateCurrency(currency); err != nil {
		return nil, err
	}
	if err := s.validateExternalID(externalID); err != nil {
		return nil, err
	}

	// Generate account ID
	accountID, err := s.generateAccountID(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to generate account ID: %w", err)
	}

	// Create account
	account := models.NewAccount(accountID, currency, externalID)
	if err := s.repo.Create(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	s.logger.Info().
		Str("account_id", account.ID).
		Str("currency", currency).
		Msg("account created")

	return account, nil
}

// GetAccount retrieves an account by ID.
func (s *service) GetAccount(ctx context.Context, accountID string) (*models.Account, error) {
	account, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return account, nil
}

// GetBalance returns the current balance for an account.
func (s *service) GetBalance(ctx context.Context, accountID string) (decimal.Decimal, error) {
	account, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		return decimal.Zero, err
	}
	return account.Balance, nil
}

// Deposit adds funds to an account with idempotency.
func (s *service) Deposit(ctx context.Context, accountID string, amount decimal.Decimal, idempotencyKey string) (*models.Transaction, error) {
	// Validate inputs
	if err := s.validateAmount(amount); err != nil {
		return nil, err
	}
	if err := s.validateIdempotencyKey(idempotencyKey); err != nil {
		return nil, err
	}

	var tx *models.Transaction
	err := s.withRetry(ctx, func() error {
		return s.repo.WithTransaction(ctx, func(txCtx context.Context) error {
			// Check for existing transaction (idempotency)
			existingTx, err := s.repo.GetTransactionByReference(txCtx, accountID, idempotencyKey)
			if err != nil {
				return err
			}
			if existingTx != nil {
				// Check if it's the same operation type
				if existingTx.Type != models.TxTypeDeposit {
					return models.ErrIdempotencyConflict
				}
				tx = existingTx
				return nil
			}

			// Get account
			account, err := s.repo.GetByID(txCtx, accountID)
			if err != nil {
				return err
			}

			// Credit account
			account.Credit(amount)

			// Update balance
			if err := s.repo.UpdateBalance(txCtx, accountID, account.Balance); err != nil {
				return err
			}

			// Create transaction record
			tx = models.NewTransaction(
				s.generateTransactionID(),
				accountID,
				models.TxTypeDeposit,
				amount,
				account.Balance,
				idempotencyKey,
			)
			if err := s.repo.CreateTransaction(txCtx, tx); err != nil {
				return err
			}

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info().
		Str("account_id", accountID).
		Str("amount", amount.String()).
		Str("transaction_id", tx.ID).
		Msg("deposit completed")

	return tx, nil
}

// Withdraw removes funds from an account with idempotency.
func (s *service) Withdraw(ctx context.Context, accountID string, amount decimal.Decimal, idempotencyKey string) (*models.Transaction, error) {
	// Validate inputs
	if err := s.validateAmount(amount); err != nil {
		return nil, err
	}
	if err := s.validateIdempotencyKey(idempotencyKey); err != nil {
		return nil, err
	}

	var tx *models.Transaction
	err := s.withRetry(ctx, func() error {
		return s.repo.WithTransaction(ctx, func(txCtx context.Context) error {
			// Check for existing transaction (idempotency)
			existingTx, err := s.repo.GetTransactionByReference(txCtx, accountID, idempotencyKey)
			if err != nil {
				return err
			}
			if existingTx != nil {
				// Check if it's the same operation type
				if existingTx.Type != models.TxTypeWithdraw {
					return models.ErrIdempotencyConflict
				}
				tx = existingTx
				return nil
			}

			// Get account
			account, err := s.repo.GetByID(txCtx, accountID)
			if err != nil {
				return err
			}

			// Check and debit account
			if !account.Debit(amount) {
				return models.ErrInsufficientBalance
			}

			// Update balance
			if err := s.repo.UpdateBalance(txCtx, accountID, account.Balance); err != nil {
				return err
			}

			// Create transaction record
			tx = models.NewTransaction(
				s.generateTransactionID(),
				accountID,
				models.TxTypeWithdraw,
				amount,
				account.Balance,
				idempotencyKey,
			)
			if err := s.repo.CreateTransaction(txCtx, tx); err != nil {
				return err
			}

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info().
		Str("account_id", accountID).
		Str("amount", amount.String()).
		Str("transaction_id", tx.ID).
		Msg("withdraw completed")

	return tx, nil
}

// DebitAccount deducts stake for a trade (internal API for trading module).
func (s *service) DebitAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (*models.Transaction, error) {
	var tx *models.Transaction
	err := s.withRetry(ctx, func() error {
		return s.repo.WithTransaction(ctx, func(txCtx context.Context) error {
			// Check for existing transaction (idempotency by refID)
			existingTx, err := s.repo.GetTransactionByReference(txCtx, accountID, refID)
			if err != nil {
				return err
			}
			if existingTx != nil {
				if existingTx.Type != models.TxTypeStake {
					return models.ErrIdempotencyConflict
				}
				tx = existingTx
				return nil
			}

			// Get account
			account, err := s.repo.GetByID(txCtx, accountID)
			if err != nil {
				return err
			}

			// Check and debit account
			if !account.Debit(amount) {
				return models.ErrInsufficientBalance
			}

			// Update balance
			if err := s.repo.UpdateBalance(txCtx, accountID, account.Balance); err != nil {
				return err
			}

			// Create transaction record
			tx = models.NewTransaction(
				s.generateTransactionID(),
				accountID,
				models.TxTypeStake,
				amount,
				account.Balance,
				refID,
			)
			if err := s.repo.CreateTransaction(txCtx, tx); err != nil {
				return err
			}

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info().
		Str("account_id", accountID).
		Str("amount", amount.String()).
		Str("reference_id", refID).
		Msg("stake deducted")

	return tx, nil
}

// CreditAccount credits payout for a winning trade (internal API for trading module).
func (s *service) CreditAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (*models.Transaction, error) {
	var tx *models.Transaction
	err := s.withRetry(ctx, func() error {
		return s.repo.WithTransaction(ctx, func(txCtx context.Context) error {
			// Check for existing transaction (idempotency by refID)
			existingTx, err := s.repo.GetTransactionByReference(txCtx, accountID, refID)
			if err != nil {
				return err
			}
			if existingTx != nil {
				if existingTx.Type != models.TxTypePayout {
					return models.ErrIdempotencyConflict
				}
				tx = existingTx
				return nil
			}

			// Get account
			account, err := s.repo.GetByID(txCtx, accountID)
			if err != nil {
				return err
			}

			// Credit account
			account.Credit(amount)

			// Update balance
			if err := s.repo.UpdateBalance(txCtx, accountID, account.Balance); err != nil {
				return err
			}

			// Create transaction record
			tx = models.NewTransaction(
				s.generateTransactionID(),
				accountID,
				models.TxTypePayout,
				amount,
				account.Balance,
				refID,
			)
			if err := s.repo.CreateTransaction(txCtx, tx); err != nil {
				return err
			}

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info().
		Str("account_id", accountID).
		Str("amount", amount.String()).
		Str("reference_id", refID).
		Msg("payout credited")

	return tx, nil
}

// RecordZeroPayout records a $0 payout for a losing trade (internal API for trading module).
func (s *service) RecordZeroPayout(ctx context.Context, accountID string, refID string) (*models.Transaction, error) {
	var tx *models.Transaction
	err := s.withRetry(ctx, func() error {
		return s.repo.WithTransaction(ctx, func(txCtx context.Context) error {
			// Check for existing transaction (idempotency by refID)
			existingTx, err := s.repo.GetTransactionByReference(txCtx, accountID, refID)
			if err != nil {
				return err
			}
			if existingTx != nil {
				if existingTx.Type != models.TxTypeZero {
					return models.ErrIdempotencyConflict
				}
				tx = existingTx
				return nil
			}

			// Get account (to verify it exists and get current balance)
			account, err := s.repo.GetByID(txCtx, accountID)
			if err != nil {
				return err
			}

			// Create transaction record with zero amount
			tx = models.NewTransaction(
				s.generateTransactionID(),
				accountID,
				models.TxTypeZero,
				decimal.Zero,
				account.Balance,
				refID,
			)
			if err := s.repo.CreateTransaction(txCtx, tx); err != nil {
				return err
			}

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info().
		Str("account_id", accountID).
		Str("reference_id", refID).
		Msg("zero payout recorded")

	return tx, nil
}
