// Package models contains domain entities for the accounts service.
package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// TransactionType represents the type of financial transaction.
type TransactionType string

const (
	// TxTypeDeposit represents external funds added to account.
	TxTypeDeposit TransactionType = "DEPOSIT"
	// TxTypeWithdraw represents external funds removed from account.
	TxTypeWithdraw TransactionType = "WITHDRAW"
	// TxTypeStake represents funds deducted for a trade.
	TxTypeStake TransactionType = "STAKE"
	// TxTypePayout represents winnings credited to account.
	TxTypePayout TransactionType = "PAYOUT"
	// TxTypeZero represents zero payout recorded (loss/tie).
	TxTypeZero TransactionType = "ZERO"
)

// Transaction represents an immutable financial transaction record.
type Transaction struct {
	ID           string          `db:"id" json:"transaction_id"`
	AccountID    string          `db:"account_id" json:"account_id"`
	Type         TransactionType `db:"type" json:"type"`
	Amount       decimal.Decimal `db:"amount" json:"amount"`
	BalanceAfter decimal.Decimal `db:"balance_after" json:"balance_after"`
	ReferenceID  string          `db:"reference_id" json:"reference_id"`
	CreatedAt    time.Time       `db:"created_at" json:"created_at"`
}

// NewTransaction creates a new Transaction with the given parameters.
func NewTransaction(id, accountID string, txType TransactionType, amount, balanceAfter decimal.Decimal, referenceID string) *Transaction {
	return &Transaction{
		ID:           id,
		AccountID:    accountID,
		Type:         txType,
		Amount:       amount,
		BalanceAfter: balanceAfter,
		ReferenceID:  referenceID,
		CreatedAt:    time.Now().UTC(),
	}
}

// IsValid checks if the transaction type is a valid enum value.
func (t TransactionType) IsValid() bool {
	switch t {
	case TxTypeDeposit, TxTypeWithdraw, TxTypeStake, TxTypePayout, TxTypeZero:
		return true
	}
	return false
}
