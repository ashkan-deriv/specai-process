// Package models defines domain entities and errors for the market service.
package models

import "errors"

// Domain errors for the market service.
var (
	// ErrInstrumentNotFound is returned when an instrument with the given symbol does not exist.
	ErrInstrumentNotFound = errors.New("instrument not found")

	// ErrInvalidSymbol is returned when an invalid instrument symbol is provided.
	ErrInvalidSymbol = errors.New("invalid instrument symbol")
)

// Error codes for API responses following the ERR-MK-XXX pattern.
const (
	// ErrCodeNotFound is the error code for instrument not found (404).
	ErrCodeNotFound = "ERR-MK-N4F"

	// ErrCodeBadRequest is the error code for invalid requests (400).
	ErrCodeBadRequest = "ERR-MK-B4R"

	// ErrCodeRateLimited is the error code for rate limit exceeded (429).
	ErrCodeRateLimited = "ERR-MK-R4L"

	// ErrCodeServerError is the error code for internal server errors (500).
	ErrCodeServerError = "ERR-MK-S5X"
)
