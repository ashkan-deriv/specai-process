// Package service provides business logic for the trading service.
package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
	"trading/config"
	"trading/gbm"
	"trading/models"
	"trading/repository"
)

// AccountService defines the interface for account operations (consumed from accounts module)
type AccountService interface {
	GetBalance(ctx context.Context, accountID string) (decimal.Decimal, error)
	DebitAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (interface{}, error)
	CreditAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (interface{}, error)
	RecordZeroPayout(ctx context.Context, accountID string, refID string) (interface{}, error)
}

// MarketService defines the interface for market operations (consumed from market module)
type MarketService interface {
	GetInstrumentParams(symbol string) (*InstrumentParams, error)
	IsInstrumentActive(symbol string) (bool, error)
}

// InstrumentParams represents instrument parameters from market service
type InstrumentParams struct {
	Symbol       string
	Volatility   decimal.Decimal
	InitialValue decimal.Decimal
	InterestRate decimal.Decimal
	QuantoDrift  decimal.Decimal
	Precision    int32
}

// TradingService defines the interface for trading business operations
type TradingService interface {
	// Proposal operations
	CreateProposal(ctx context.Context, accountID string, stake decimal.Decimal, series string) (*models.Proposal, error)
	GetProposal(ctx context.Context, proposalID string) (*models.Proposal, error)

	// Trade execution
	ExecuteTrade(ctx context.Context, proposalID string, direction models.Direction) (*models.TradeResult, error)

	// Portfolio operations
	ListContracts(ctx context.Context, accountID string, filters models.ContractFilters) (*models.ContractList, error)
	GetContract(ctx context.Context, contractID string, accountID string) (*models.Contract, error)
	GetAccountSummary(ctx context.Context, accountID string) (*models.AccountSummary, error)
}

// service implements TradingService
type service struct {
	repo           repository.Repository
	db             *sqlx.DB
	accountService AccountService
	marketService  MarketService
	gbmGenerator   gbm.Generator
	logger         zerolog.Logger
	proposalTTL    time.Duration
}

// New creates a new TradingService instance
func New(
	db *sqlx.DB,
	repo repository.Repository,
	accountService AccountService,
	marketService MarketService,
	logger zerolog.Logger,
	cfg *config.Config,
) TradingService {
	return &service{
		repo:           repo,
		db:             db,
		accountService: accountService,
		marketService:  marketService,
		gbmGenerator:   gbm.NewGenerator(),
		logger:         logger.With().Str("component", "trading_service").Logger(),
		proposalTTL:    cfg.ProposalTTL,
	}
}

// NewWithGenerator creates a TradingService with a custom GBM generator (for testing)
func NewWithGenerator(
	db *sqlx.DB,
	repo repository.Repository,
	accountService AccountService,
	marketService MarketService,
	gbmGenerator gbm.Generator,
	logger zerolog.Logger,
	cfg *config.Config,
) TradingService {
	return &service{
		repo:           repo,
		db:             db,
		accountService: accountService,
		marketService:  marketService,
		gbmGenerator:   gbmGenerator,
		logger:         logger.With().Str("component", "trading_service").Logger(),
		proposalTTL:    cfg.ProposalTTL,
	}
}

// generateProposalID creates a new proposal ID
func (s *service) generateProposalID() string {
	id := uuid.New().String()
	return fmt.Sprintf("prop-%s", id)
}

// generateContractID creates a new contract ID
func (s *service) generateContractID() string {
	id := uuid.New().String()
	return fmt.Sprintf("ctr-%s", id)
}

// validateStake validates the stake amount
func (s *service) validateStake(stake decimal.Decimal) error {
	minStake := decimal.RequireFromString(config.MinStake)
	maxStake := decimal.RequireFromString(config.MaxStake)

	if stake.LessThan(minStake) {
		return models.ErrInvalidStakeMin
	}
	if stake.GreaterThan(maxStake) {
		return models.ErrInvalidStakeMax
	}
	// Check for max 2 decimal places
	if stake.Exponent() < -2 {
		return models.ErrInvalidStake
	}
	return nil
}

// validateSeries validates the series name
func (s *service) validateSeries(series string) error {
	if !config.IsValidSeries(series) {
		return models.ErrInvalidSeries
	}
	return nil
}

// calculatePayout calculates the potential payout for a stake
func (s *service) calculatePayout(stake decimal.Decimal) decimal.Decimal {
	divisor := decimal.RequireFromString(config.PayoutDivisor)
	return stake.Div(divisor).Round(2)
}

// calculateProfit calculates the profit/loss based on result
func (s *service) calculateProfit(stake, payout decimal.Decimal, won bool) decimal.Decimal {
	if won {
		return payout.Sub(stake)
	}
	return stake.Neg()
}

// evaluateResult determines if a trade won or lost
func (s *service) evaluateResult(direction models.Direction, referenceClose, exitClose decimal.Decimal) models.Result {
	comparison := exitClose.Cmp(referenceClose)

	switch direction {
	case models.DirectionUp:
		if comparison > 0 { // exit > reference (strictly greater)
			return models.ResultWon
		}
		return models.ResultLost // exit <= reference (includes tie)
	case models.DirectionDown:
		if comparison < 0 { // exit < reference (strictly less)
			return models.ResultWon
		}
		return models.ResultLost // exit >= reference (includes tie)
	}

	return models.ResultLost // Fallback
}

// withRetry executes a function with retry for serialization conflicts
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
	return models.ErrInternal
}

// isSerializationError checks if the error is a PostgreSQL serialization failure
func isSerializationError(err error) bool {
	if pqErr, ok := err.(*pq.Error); ok {
		// 40001 is the PostgreSQL error code for serialization_failure
		return pqErr.Code == "40001"
	}
	return false
}

// getGBMParams converts market service params to GBM params
func (s *service) getGBMParams(series string) (gbm.InstrumentParams, error) {
	// If market service is available, use it
	if s.marketService != nil {
		params, err := s.marketService.GetInstrumentParams(series)
		if err != nil {
			return gbm.InstrumentParams{}, err
		}
		return gbm.InstrumentParams{
			Symbol:       params.Symbol,
			Volatility:   params.Volatility,
			InitialValue: params.InitialValue,
			InterestRate: params.InterestRate,
			QuantoDrift:  params.QuantoDrift,
			Precision:    params.Precision,
		}, nil
	}

	// Fallback to default params
	params, ok := gbm.GetDefaultParams(series)
	if !ok {
		return gbm.InstrumentParams{}, models.ErrInvalidSeries
	}
	return params, nil
}

// CreateProposal creates a new trade proposal
func (s *service) CreateProposal(ctx context.Context, accountID string, stake decimal.Decimal, series string) (*models.Proposal, error) {
	// Validate inputs
	if err := s.validateStake(stake); err != nil {
		return nil, err
	}
	if err := s.validateSeries(series); err != nil {
		return nil, err
	}

	// Check if instrument is active (if market service available)
	if s.marketService != nil {
		isActive, err := s.marketService.IsInstrumentActive(series)
		if err != nil {
			return nil, err
		}
		if !isActive {
			return nil, models.ErrInvalidSeries
		}
	}

	// Validate balance
	balance, err := s.accountService.GetBalance(ctx, accountID)
	if err != nil {
		// Map account not found error
		if strings.Contains(err.Error(), "not found") {
			return nil, models.ErrAccountNotFound
		}
		return nil, fmt.Errorf("get balance: %w", err)
	}
	if balance.LessThan(stake) {
		return nil, models.ErrInsufficientBalance
	}

	// Get GBM parameters
	gbmParams, err := s.getGBMParams(series)
	if err != nil {
		return nil, fmt.Errorf("get instrument params: %w", err)
	}

	// Generate candles
	candles, err := s.gbmGenerator.GenerateSeries(gbmParams, config.SnapshotCandleCount)
	if err != nil {
		return nil, fmt.Errorf("generate candles: %w", err)
	}

	// Create proposal
	now := time.Now().UTC()
	proposal := &models.Proposal{
		ID:             s.generateProposalID(),
		AccountID:      accountID,
		Stake:          stake,
		Series:         series,
		Payout:         s.calculatePayout(stake),
		Candles:        candles,
		ReferenceClose: models.CandleArray(candles).GetLastClose(),
		ExpiresAt:      now.Add(s.proposalTTL),
		CreatedAt:      now,
	}

	// Delete existing proposal for this account (one active per account)
	if err := s.repo.DeleteProposalByAccount(ctx, accountID); err != nil {
		return nil, fmt.Errorf("delete existing proposal: %w", err)
	}

	// Save new proposal
	if err := s.repo.CreateProposal(ctx, proposal); err != nil {
		return nil, fmt.Errorf("create proposal: %w", err)
	}

	s.logger.Info().
		Str("proposal_id", proposal.ID).
		Str("account_id", accountID).
		Str("stake", stake.String()).
		Str("series", series).
		Msg("proposal created")

	return proposal, nil
}

// GetProposal retrieves a proposal by ID
func (s *service) GetProposal(ctx context.Context, proposalID string) (*models.Proposal, error) {
	proposal, err := s.repo.GetProposal(ctx, proposalID)
	if err != nil {
		return nil, err
	}
	return proposal, nil
}

// ExecuteTrade executes a trade with the given direction
func (s *service) ExecuteTrade(ctx context.Context, proposalID string, direction models.Direction) (*models.TradeResult, error) {
	var result *models.TradeResult

	err := s.withRetry(ctx, func() error {
		return s.repo.WithTransaction(ctx, func(ctx context.Context, tx *sqlx.Tx) error {
			txRepo := repository.NewTransactional(tx)

			// Get and lock proposal
			proposal, err := txRepo.GetProposal(ctx, proposalID)
			if err != nil {
				return err
			}

			// Check if proposal is expired
			if proposal.IsExpired() {
				return models.ErrProposalExpired
			}

			// Debit stake from account
			contractID := s.generateContractID()
			_, err = s.accountService.DebitAccount(ctx, proposal.AccountID, proposal.Stake, contractID)
			if err != nil {
				if strings.Contains(err.Error(), "insufficient") {
					return models.ErrInsufficientBalance
				}
				return fmt.Errorf("debit account: %w", err)
			}

			// Get GBM parameters for continuation
			gbmParams, err := s.getGBMParams(proposal.Series)
			if err != nil {
				return fmt.Errorf("get instrument params: %w", err)
			}

			// Generate continuation candles
			continuationCandles, err := s.gbmGenerator.GenerateContinuation(
				gbmParams,
				proposal.ReferenceClose,
				config.ContinuationCandleCount,
			)
			if err != nil {
				return fmt.Errorf("generate continuation: %w", err)
			}

			// Get exit close (close of last continuation candle)
			exitClose := models.CandleArray(continuationCandles).GetLastClose()

			// Evaluate result
			tradeResult := s.evaluateResult(direction, proposal.ReferenceClose, exitClose)

			// Calculate payout and profit
			var payout decimal.Decimal
			if tradeResult == models.ResultWon {
				payout = proposal.Payout
				// Credit payout to account
				_, err = s.accountService.CreditAccount(ctx, proposal.AccountID, payout, contractID)
				if err != nil {
					return fmt.Errorf("credit account: %w", err)
				}
			} else {
				payout = decimal.Zero
				// Record zero payout for loss
				_, err = s.accountService.RecordZeroPayout(ctx, proposal.AccountID, contractID)
				if err != nil {
					return fmt.Errorf("record zero payout: %w", err)
				}
			}

			profit := s.calculateProfit(proposal.Stake, payout, tradeResult == models.ResultWon)

			// Create contract
			now := time.Now().UTC()
			contract := &models.Contract{
				ID:                  contractID,
				AccountID:           proposal.AccountID,
				ProposalID:          proposal.ID,
				Stake:               proposal.Stake,
				Series:              proposal.Series,
				Direction:           direction,
				Result:              tradeResult,
				Payout:              payout,
				Profit:              profit,
				ReferenceClose:      proposal.ReferenceClose,
				ExitClose:           exitClose,
				SnapshotCandles:     proposal.Candles,
				ContinuationCandles: continuationCandles,
				CreatedAt:           proposal.CreatedAt,
				ExecutedAt:          now,
			}

			if err := txRepo.CreateContract(ctx, contract); err != nil {
				return fmt.Errorf("create contract: %w", err)
			}

			// Delete consumed proposal
			if err := txRepo.DeleteProposal(ctx, proposalID); err != nil {
				return fmt.Errorf("delete proposal: %w", err)
			}

			// Get updated balance
			balanceAfter, err := s.accountService.GetBalance(ctx, proposal.AccountID)
			if err != nil {
				return fmt.Errorf("get balance: %w", err)
			}

			result = &models.TradeResult{
				Contract:     contract,
				BalanceAfter: balanceAfter,
			}

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info().
		Str("contract_id", result.Contract.ID).
		Str("account_id", result.Contract.AccountID).
		Str("direction", string(result.Contract.Direction)).
		Str("result", string(result.Contract.Result)).
		Str("profit", result.Contract.Profit.String()).
		Msg("trade executed")

	return result, nil
}

// ListContracts retrieves a paginated list of contracts
func (s *service) ListContracts(ctx context.Context, accountID string, filters models.ContractFilters) (*models.ContractList, error) {
	// Validate filters
	if filters.DateFrom != nil && filters.DateTo != nil {
		if filters.DateFrom.After(*filters.DateTo) {
			return nil, models.ErrInvalidDateRange
		}
	}

	if filters.Limit > 100 {
		return nil, models.ErrLimitExceeded
	}

	if filters.Series != nil {
		if !config.IsValidSeries(*filters.Series) {
			return nil, models.ErrInvalidSeriesFilter
		}
	}

	return s.repo.ListContracts(ctx, accountID, filters)
}

// GetContract retrieves a contract by ID with ownership verification
func (s *service) GetContract(ctx context.Context, contractID string, accountID string) (*models.Contract, error) {
	contract, err := s.repo.GetContract(ctx, contractID)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if contract.AccountID != accountID {
		return nil, models.ErrAccessDenied
	}

	return contract, nil
}

// GetAccountSummary retrieves aggregated trading statistics for an account
func (s *service) GetAccountSummary(ctx context.Context, accountID string) (*models.AccountSummary, error) {
	// Verify account exists
	_, err := s.accountService.GetBalance(ctx, accountID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, models.ErrAccountNotFound
		}
		return nil, fmt.Errorf("get balance: %w", err)
	}

	return s.repo.GetAccountStats(ctx, accountID)
}
