// Package handlers provides HTTP request handling for the accounts service.
package handlers

import (
	"time"

	"github.com/swipegame/accounts/models"
)

// CreateAccountRequest represents the request body for creating an account.
type CreateAccountRequest struct {
	Currency   string  `json:"currency" binding:"required,len=3"`
	ExternalID *string `json:"external_id,omitempty"`
}

// DepositRequest represents the request body for depositing funds.
type DepositRequest struct {
	Amount         string `json:"amount" binding:"required"`
	IdempotencyKey string `json:"idempotency_key" binding:"required,uuid4"`
}

// WithdrawRequest represents the request body for withdrawing funds.
type WithdrawRequest struct {
	Amount         string `json:"amount" binding:"required"`
	IdempotencyKey string `json:"idempotency_key" binding:"required,uuid4"`
}

// AccountResponse represents the response for account operations.
type AccountResponse struct {
	ID         string  `json:"id"`
	Currency   string  `json:"currency"`
	Balance    string  `json:"balance"`
	ExternalID *string `json:"external_id"`
	CreatedAt  string  `json:"created_at"`
}

// TransactionResponse represents the response for transaction operations.
type TransactionResponse struct {
	TransactionID string `json:"transaction_id"`
	AccountID     string `json:"account_id"`
	Type          string `json:"type"`
	Amount        string `json:"amount"`
	BalanceAfter  string `json:"balance_after"`
	ReferenceID   string `json:"reference_id"`
	CreatedAt     string `json:"created_at"`
}

// ErrorResponse represents the standard error response format.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error information.
type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status    string `json:"status"`
	Database  string `json:"database"`
	Timestamp string `json:"timestamp"`
}

// ToAccountResponse converts a domain Account to an API response.
func ToAccountResponse(account *models.Account) *AccountResponse {
	return &AccountResponse{
		ID:         account.ID,
		Currency:   account.Currency,
		Balance:    account.Balance.StringFixed(2),
		ExternalID: account.ExternalID,
		CreatedAt:  account.CreatedAt.Format(time.RFC3339Nano),
	}
}

// ToTransactionResponse converts a domain Transaction to an API response.
func ToTransactionResponse(tx *models.Transaction) *TransactionResponse {
	return &TransactionResponse{
		TransactionID: tx.ID,
		AccountID:     tx.AccountID,
		Type:          string(tx.Type),
		Amount:        tx.Amount.StringFixed(2),
		BalanceAfter:  tx.BalanceAfter.StringFixed(2),
		ReferenceID:   tx.ReferenceID,
		CreatedAt:     tx.CreatedAt.Format(time.RFC3339Nano),
	}
}

// NewErrorResponse creates a new error response.
func NewErrorResponse(code models.ErrorCode, message string, details map[string]string) *ErrorResponse {
	return &ErrorResponse{
		Error: ErrorDetail{
			Code:    string(code),
			Message: message,
			Details: details,
		},
	}
}
