package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
	"trading/models"
)

// Repository defines the interface for trading data operations
type Repository interface {
	// Proposal operations
	CreateProposal(ctx context.Context, proposal *models.Proposal) error
	GetProposal(ctx context.Context, proposalID string) (*models.Proposal, error)
	GetProposalByAccount(ctx context.Context, accountID string) (*models.Proposal, error)
	DeleteProposal(ctx context.Context, proposalID string) error
	DeleteProposalByAccount(ctx context.Context, accountID string) error

	// Contract operations
	CreateContract(ctx context.Context, contract *models.Contract) error
	GetContract(ctx context.Context, contractID string) (*models.Contract, error)
	ListContracts(ctx context.Context, accountID string, filters models.ContractFilters) (*models.ContractList, error)
	GetAccountStats(ctx context.Context, accountID string) (*models.AccountSummary, error)

	// Transaction management
	WithTransaction(ctx context.Context, fn func(ctx context.Context, tx *sqlx.Tx) error) error
}

// repository implements the Repository interface
type repository struct {
	db *sqlx.DB
}

// New creates a new repository instance
func New(db *sqlx.DB) Repository {
	return &repository{db: db}
}

// WithTransaction executes a function within a SERIALIZABLE transaction
func (r *repository) WithTransaction(ctx context.Context, fn func(ctx context.Context, tx *sqlx.Tx) error) error {
	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	if err := fn(ctx, tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback failed: %v (original error: %w)", rbErr, err)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// CreateProposal inserts a new proposal into the database
func (r *repository) CreateProposal(ctx context.Context, proposal *models.Proposal) error {
	const query = `
		INSERT INTO proposals (
			id, account_id, stake, series, payout, candles,
			reference_close, expires_at, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		proposal.ID,
		proposal.AccountID,
		proposal.Stake,
		proposal.Series,
		proposal.Payout,
		proposal.Candles,
		proposal.ReferenceClose,
		proposal.ExpiresAt,
		proposal.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create proposal: %w", err)
	}

	return nil
}

// GetProposal retrieves a proposal by ID
func (r *repository) GetProposal(ctx context.Context, proposalID string) (*models.Proposal, error) {
	const query = `
		SELECT id, account_id, stake, series, payout, candles,
			   reference_close, expires_at, created_at
		FROM proposals
		WHERE id = $1
	`

	var proposal models.Proposal
	if err := r.db.GetContext(ctx, &proposal, query, proposalID); err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrProposalNotFound
		}
		return nil, fmt.Errorf("get proposal: %w", err)
	}

	return &proposal, nil
}

// GetProposalByAccount retrieves the active proposal for an account
func (r *repository) GetProposalByAccount(ctx context.Context, accountID string) (*models.Proposal, error) {
	const query = `
		SELECT id, account_id, stake, series, payout, candles,
			   reference_close, expires_at, created_at
		FROM proposals
		WHERE account_id = $1
	`

	var proposal models.Proposal
	if err := r.db.GetContext(ctx, &proposal, query, accountID); err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrProposalNotFound
		}
		return nil, fmt.Errorf("get proposal by account: %w", err)
	}

	return &proposal, nil
}

// DeleteProposal removes a proposal by ID
func (r *repository) DeleteProposal(ctx context.Context, proposalID string) error {
	const query = `DELETE FROM proposals WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, proposalID)
	if err != nil {
		return fmt.Errorf("delete proposal: %w", err)
	}

	return nil
}

// DeleteProposalByAccount removes all proposals for an account
func (r *repository) DeleteProposalByAccount(ctx context.Context, accountID string) error {
	const query = `DELETE FROM proposals WHERE account_id = $1`

	_, err := r.db.ExecContext(ctx, query, accountID)
	if err != nil {
		return fmt.Errorf("delete proposal by account: %w", err)
	}

	return nil
}

// CreateContract inserts a new contract into the database
func (r *repository) CreateContract(ctx context.Context, contract *models.Contract) error {
	const query = `
		INSERT INTO contracts (
			id, account_id, proposal_id, stake, series, direction,
			result, payout, profit, reference_close, exit_close,
			snapshot_candles, continuation_candles, created_at, executed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		contract.ID,
		contract.AccountID,
		contract.ProposalID,
		contract.Stake,
		contract.Series,
		contract.Direction,
		contract.Result,
		contract.Payout,
		contract.Profit,
		contract.ReferenceClose,
		contract.ExitClose,
		contract.SnapshotCandles,
		contract.ContinuationCandles,
		contract.CreatedAt,
		contract.ExecutedAt,
	)
	if err != nil {
		return fmt.Errorf("create contract: %w", err)
	}

	return nil
}

// GetContract retrieves a contract by ID
func (r *repository) GetContract(ctx context.Context, contractID string) (*models.Contract, error) {
	const query = `
		SELECT id, account_id, proposal_id, stake, series, direction,
			   result, payout, profit, reference_close, exit_close,
			   snapshot_candles, continuation_candles, created_at, executed_at
		FROM contracts
		WHERE id = $1
	`

	var contract models.Contract
	if err := r.db.GetContext(ctx, &contract, query, contractID); err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrContractNotFound
		}
		return nil, fmt.Errorf("get contract: %w", err)
	}

	return &contract, nil
}

// ListContracts retrieves a paginated list of contracts with optional filters
func (r *repository) ListContracts(ctx context.Context, accountID string, filters models.ContractFilters) (*models.ContractList, error) {
	// Build the WHERE clause
	conditions := []string{"account_id = $1"}
	args := []interface{}{accountID}
	argNum := 2

	if filters.DateFrom != nil {
		conditions = append(conditions, fmt.Sprintf("executed_at >= $%d", argNum))
		args = append(args, *filters.DateFrom)
		argNum++
	}

	if filters.DateTo != nil {
		// Add one day to include the entire end date
		endDate := filters.DateTo.Add(24 * time.Hour)
		conditions = append(conditions, fmt.Sprintf("executed_at < $%d", argNum))
		args = append(args, endDate)
		argNum++
	}

	if filters.Series != nil {
		conditions = append(conditions, fmt.Sprintf("series = $%d", argNum))
		args = append(args, *filters.Series)
		argNum++
	}

	if filters.Result != nil {
		conditions = append(conditions, fmt.Sprintf("result = $%d", argNum))
		args = append(args, *filters.Result)
		argNum++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count total matching records
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM contracts WHERE %s`, whereClause)
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, fmt.Errorf("count contracts: %w", err)
	}

	// Set default limit if not specified
	limit := filters.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	offset := filters.Offset
	if offset < 0 {
		offset = 0
	}

	// Fetch contracts with pagination
	selectQuery := fmt.Sprintf(`
		SELECT id, stake, series, direction, result, payout, profit, executed_at
		FROM contracts
		WHERE %s
		ORDER BY executed_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argNum, argNum+1)

	args = append(args, limit, offset)

	var contracts []models.ContractSummary
	if err := r.db.SelectContext(ctx, &contracts, selectQuery, args...); err != nil {
		return nil, fmt.Errorf("list contracts: %w", err)
	}

	return &models.ContractList{
		Contracts: contracts,
		Total:     total,
		Limit:     limit,
		Offset:    offset,
	}, nil
}

// GetAccountStats retrieves aggregated trading statistics for an account
func (r *repository) GetAccountStats(ctx context.Context, accountID string) (*models.AccountSummary, error) {
	const query = `
		SELECT
			COUNT(*) as total_trades,
			COALESCE(SUM(CASE WHEN result = 'won' THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(SUM(CASE WHEN result = 'lost' THEN 1 ELSE 0 END), 0) as total_losses,
			COALESCE(SUM(stake), 0) as total_staked,
			COALESCE(SUM(payout), 0) as total_payout,
			COALESCE(MAX(CASE WHEN result = 'won' THEN profit ELSE 0 END), 0) as largest_win,
			COALESCE(MIN(CASE WHEN result = 'lost' THEN profit ELSE 0 END), 0) as largest_loss
		FROM contracts
		WHERE account_id = $1
	`

	var stats struct {
		TotalTrades  int             `db:"total_trades"`
		TotalWins    int             `db:"total_wins"`
		TotalLosses  int             `db:"total_losses"`
		TotalStaked  decimal.Decimal `db:"total_staked"`
		TotalPayout  decimal.Decimal `db:"total_payout"`
		LargestWin   decimal.Decimal `db:"largest_win"`
		LargestLoss  decimal.Decimal `db:"largest_loss"`
	}

	if err := r.db.GetContext(ctx, &stats, query, accountID); err != nil {
		return nil, fmt.Errorf("get account stats: %w", err)
	}

	// Calculate win rate
	var winRate decimal.Decimal
	if stats.TotalTrades > 0 {
		winRate = decimal.NewFromInt(int64(stats.TotalWins)).
			Mul(decimal.NewFromInt(100)).
			Div(decimal.NewFromInt(int64(stats.TotalTrades)))
	}

	// Calculate net profit
	netProfit := stats.TotalPayout.Sub(stats.TotalStaked)

	// Calculate current streak
	streak, streakType := r.calculateStreak(ctx, accountID)

	return &models.AccountSummary{
		AccountID:     accountID,
		TotalTrades:   stats.TotalTrades,
		TotalWins:     stats.TotalWins,
		TotalLosses:   stats.TotalLosses,
		WinRate:       winRate,
		TotalStaked:   stats.TotalStaked,
		TotalPayout:   stats.TotalPayout,
		NetProfit:     netProfit,
		LargestWin:    stats.LargestWin,
		LargestLoss:   stats.LargestLoss,
		CurrentStreak: streak,
		StreakType:    streakType,
		CalculatedAt:  time.Now().UTC(),
	}, nil
}

// calculateStreak calculates the current winning or losing streak
func (r *repository) calculateStreak(ctx context.Context, accountID string) (int, string) {
	const query = `
		SELECT result
		FROM contracts
		WHERE account_id = $1
		ORDER BY executed_at DESC
		LIMIT 100
	`

	var results []string
	if err := r.db.SelectContext(ctx, &results, query, accountID); err != nil || len(results) == 0 {
		return 0, ""
	}

	// Determine streak type from most recent result
	streakType := results[0]
	streak := 0

	for _, result := range results {
		if result == streakType {
			streak++
		} else {
			break
		}
	}

	// Convert result to streak type ("won" -> "win", "lost" -> "loss")
	if streakType == "won" {
		return streak, "win"
	}
	return streak, "loss"
}

// TransactionalRepository provides repository methods that can be used within a transaction
type TransactionalRepository struct {
	tx *sqlx.Tx
}

// NewTransactional creates a repository that operates within a transaction
func NewTransactional(tx *sqlx.Tx) *TransactionalRepository {
	return &TransactionalRepository{tx: tx}
}

// CreateProposal inserts a new proposal within the transaction
func (tr *TransactionalRepository) CreateProposal(ctx context.Context, proposal *models.Proposal) error {
	const query = `
		INSERT INTO proposals (
			id, account_id, stake, series, payout, candles,
			reference_close, expires_at, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
	`

	_, err := tr.tx.ExecContext(ctx, query,
		proposal.ID,
		proposal.AccountID,
		proposal.Stake,
		proposal.Series,
		proposal.Payout,
		proposal.Candles,
		proposal.ReferenceClose,
		proposal.ExpiresAt,
		proposal.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create proposal: %w", err)
	}

	return nil
}

// GetProposal retrieves a proposal by ID within the transaction
func (tr *TransactionalRepository) GetProposal(ctx context.Context, proposalID string) (*models.Proposal, error) {
	const query = `
		SELECT id, account_id, stake, series, payout, candles,
			   reference_close, expires_at, created_at
		FROM proposals
		WHERE id = $1
		FOR UPDATE
	`

	var proposal models.Proposal
	if err := tr.tx.GetContext(ctx, &proposal, query, proposalID); err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrProposalNotFound
		}
		return nil, fmt.Errorf("get proposal: %w", err)
	}

	return &proposal, nil
}

// DeleteProposal removes a proposal by ID within the transaction
func (tr *TransactionalRepository) DeleteProposal(ctx context.Context, proposalID string) error {
	const query = `DELETE FROM proposals WHERE id = $1`

	_, err := tr.tx.ExecContext(ctx, query, proposalID)
	if err != nil {
		return fmt.Errorf("delete proposal: %w", err)
	}

	return nil
}

// DeleteProposalByAccount removes all proposals for an account within the transaction
func (tr *TransactionalRepository) DeleteProposalByAccount(ctx context.Context, accountID string) error {
	const query = `DELETE FROM proposals WHERE account_id = $1`

	_, err := tr.tx.ExecContext(ctx, query, accountID)
	if err != nil {
		return fmt.Errorf("delete proposal by account: %w", err)
	}

	return nil
}

// CreateContract inserts a new contract within the transaction
func (tr *TransactionalRepository) CreateContract(ctx context.Context, contract *models.Contract) error {
	const query = `
		INSERT INTO contracts (
			id, account_id, proposal_id, stake, series, direction,
			result, payout, profit, reference_close, exit_close,
			snapshot_candles, continuation_candles, created_at, executed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		)
	`

	_, err := tr.tx.ExecContext(ctx, query,
		contract.ID,
		contract.AccountID,
		contract.ProposalID,
		contract.Stake,
		contract.Series,
		contract.Direction,
		contract.Result,
		contract.Payout,
		contract.Profit,
		contract.ReferenceClose,
		contract.ExitClose,
		contract.SnapshotCandles,
		contract.ContinuationCandles,
		contract.CreatedAt,
		contract.ExecutedAt,
	)
	if err != nil {
		return fmt.Errorf("create contract: %w", err)
	}

	return nil
}
