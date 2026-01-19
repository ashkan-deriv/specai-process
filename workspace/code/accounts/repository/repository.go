// Package repository provides database operations for the accounts service.
package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
	"github.com/swipegame/accounts/models"
)

// contextKey is a custom type for context keys to avoid collisions.
type contextKey string

const txKey contextKey = "tx"

// AccountRepository defines the interface for account data operations.
type AccountRepository interface {
	// Account operations
	Create(ctx context.Context, account *models.Account) error
	GetByID(ctx context.Context, accountID string) (*models.Account, error)
	UpdateBalance(ctx context.Context, accountID string, newBalance decimal.Decimal) error
	GetNextID(ctx context.Context) (int64, error)

	// Transaction operations
	CreateTransaction(ctx context.Context, tx *models.Transaction) error
	GetTransactionByReference(ctx context.Context, accountID, referenceID string) (*models.Transaction, error)

	// Transaction management
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// repository implements AccountRepository with PostgreSQL.
type repository struct {
	db *sqlx.DB
}

// New creates a new repository instance.
func New(db *sqlx.DB) AccountRepository {
	return &repository{db: db}
}

// getExecutor returns the transaction from context if available, otherwise the db.
func (r *repository) getExecutor(ctx context.Context) sqlx.ExtContext {
	if tx, ok := ctx.Value(txKey).(*sqlx.Tx); ok {
		return tx
	}
	return r.db
}

// WithTransaction wraps operations in a SERIALIZABLE transaction.
func (r *repository) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return err
	}

	txCtx := context.WithValue(ctx, txKey, tx)
	if err := fn(txCtx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Create inserts a new account into the database.
func (r *repository) Create(ctx context.Context, account *models.Account) error {
	exec := r.getExecutor(ctx)
	query := `
		INSERT INTO accounts (id, currency, balance, external_id, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := exec.ExecContext(ctx, query,
		account.ID,
		account.Currency,
		account.Balance,
		account.ExternalID,
		account.CreatedAt,
	)
	return err
}

// GetByID retrieves an account by its ID.
func (r *repository) GetByID(ctx context.Context, accountID string) (*models.Account, error) {
	exec := r.getExecutor(ctx)
	var account models.Account
	query := `
		SELECT id, currency, balance, external_id, created_at
		FROM accounts
		WHERE id = $1
	`
	err := sqlx.GetContext(ctx, exec, &account, query, accountID)
	if err == sql.ErrNoRows {
		return nil, models.ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// UpdateBalance updates the balance for an account.
func (r *repository) UpdateBalance(ctx context.Context, accountID string, newBalance decimal.Decimal) error {
	exec := r.getExecutor(ctx)
	query := `
		UPDATE accounts
		SET balance = $1
		WHERE id = $2
	`
	result, err := exec.ExecContext(ctx, query, newBalance, accountID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return models.ErrAccountNotFound
	}
	return nil
}

// GetNextID retrieves the next account ID from the sequence.
func (r *repository) GetNextID(ctx context.Context) (int64, error) {
	exec := r.getExecutor(ctx)
	var id int64
	query := `SELECT nextval('account_id_seq')`
	err := sqlx.GetContext(ctx, exec, &id, query)
	return id, err
}

// CreateTransaction inserts a new transaction record.
func (r *repository) CreateTransaction(ctx context.Context, tx *models.Transaction) error {
	exec := r.getExecutor(ctx)
	query := `
		INSERT INTO transactions (id, account_id, type, amount, balance_after, reference_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := exec.ExecContext(ctx, query,
		tx.ID,
		tx.AccountID,
		tx.Type,
		tx.Amount,
		tx.BalanceAfter,
		tx.ReferenceID,
		tx.CreatedAt,
	)
	return err
}

// GetTransactionByReference finds a transaction by account ID and reference ID.
func (r *repository) GetTransactionByReference(ctx context.Context, accountID, referenceID string) (*models.Transaction, error) {
	exec := r.getExecutor(ctx)
	var tx models.Transaction
	query := `
		SELECT id, account_id, type, amount, balance_after, reference_id, created_at
		FROM transactions
		WHERE account_id = $1 AND reference_id = $2
	`
	err := sqlx.GetContext(ctx, exec, &tx, query, accountID, referenceID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &tx, nil
}
