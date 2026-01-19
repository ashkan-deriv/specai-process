// Package models contains domain entities for the accounts service.
package models

import "errors"

// Domain errors for the accounts service.
var (
	// ErrAccountNotFound indicates the requested account does not exist.
	ErrAccountNotFound = errors.New("account not found")

	// ErrInsufficientBalance indicates the account balance is less than the requested amount.
	ErrInsufficientBalance = errors.New("insufficient balance")

	// ErrInvalidCurrency indicates the currency code is not valid ISO 4217.
	ErrInvalidCurrency = errors.New("invalid currency code")

	// ErrInvalidAmount indicates the amount format is invalid.
	ErrInvalidAmount = errors.New("invalid amount format")

	// ErrInvalidIdempotencyKey indicates the idempotency key is not a valid UUID.
	ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")

	// ErrIdempotencyConflict indicates the idempotency key was used for a different operation.
	ErrIdempotencyConflict = errors.New("idempotency key conflict")

	// ErrExternalIDTooLong indicates the external_id exceeds maximum length.
	ErrExternalIDTooLong = errors.New("external_id exceeds maximum length")

	// ErrAmountTooLarge indicates the amount exceeds the maximum allowed.
	ErrAmountTooLarge = errors.New("amount exceeds maximum allowed")

	// ErrAmountNonPositive indicates the amount must be positive.
	ErrAmountNonPositive = errors.New("amount must be positive")

	// ErrMaxRetriesExceeded indicates the maximum number of retries was exceeded.
	ErrMaxRetriesExceeded = errors.New("maximum retries exceeded due to serialization conflicts")
)

// ErrorCode maps domain errors to API error codes.
type ErrorCode string

const (
	ErrCodeInvalidCurrency      ErrorCode = "ERR-AC-V2L"
	ErrCodeExternalIDTooLong    ErrorCode = "ERR-AC-X5N"
	ErrCodeInvalidAmount        ErrorCode = "ERR-AC-A7B"
	ErrCodeInvalidIdempotencyKey ErrorCode = "ERR-AC-B8C"
	ErrCodeInsufficientBalance  ErrorCode = "ERR-AC-F2G"
	ErrCodeAccountNotFound      ErrorCode = "ERR-AC-K8M"
	ErrCodeIdempotencyConflict  ErrorCode = "ERR-AC-D1E"
	ErrCodeInternalError        ErrorCode = "ERR-AC-S9Q"
)

// GetErrorCode returns the API error code for a given domain error.
func GetErrorCode(err error) ErrorCode {
	switch {
	case errors.Is(err, ErrInvalidCurrency):
		return ErrCodeInvalidCurrency
	case errors.Is(err, ErrExternalIDTooLong):
		return ErrCodeExternalIDTooLong
	case errors.Is(err, ErrInvalidAmount), errors.Is(err, ErrAmountTooLarge), errors.Is(err, ErrAmountNonPositive):
		return ErrCodeInvalidAmount
	case errors.Is(err, ErrInvalidIdempotencyKey):
		return ErrCodeInvalidIdempotencyKey
	case errors.Is(err, ErrInsufficientBalance):
		return ErrCodeInsufficientBalance
	case errors.Is(err, ErrAccountNotFound):
		return ErrCodeAccountNotFound
	case errors.Is(err, ErrIdempotencyConflict):
		return ErrCodeIdempotencyConflict
	default:
		return ErrCodeInternalError
	}
}
