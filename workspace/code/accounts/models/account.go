// Package models contains domain entities for the accounts service.
package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Account represents a trading account with balance information.
type Account struct {
	ID         string          `db:"id" json:"id"`
	Currency   string          `db:"currency" json:"currency"`
	Balance    decimal.Decimal `db:"balance" json:"balance"`
	ExternalID *string         `db:"external_id" json:"external_id"`
	CreatedAt  time.Time       `db:"created_at" json:"created_at"`
}

// NewAccount creates a new Account with the given parameters.
func NewAccount(id, currency string, externalID *string) *Account {
	return &Account{
		ID:         id,
		Currency:   currency,
		Balance:    decimal.Zero,
		ExternalID: externalID,
		CreatedAt:  time.Now().UTC(),
	}
}

// CanDebit checks if the account has sufficient balance for the given amount.
func (a *Account) CanDebit(amount decimal.Decimal) bool {
	return a.Balance.GreaterThanOrEqual(amount)
}

// Debit subtracts the amount from balance. Returns false if insufficient funds.
func (a *Account) Debit(amount decimal.Decimal) bool {
	if !a.CanDebit(amount) {
		return false
	}
	a.Balance = a.Balance.Sub(amount)
	return true
}

// Credit adds the amount to the balance.
func (a *Account) Credit(amount decimal.Decimal) {
	a.Balance = a.Balance.Add(amount)
}
