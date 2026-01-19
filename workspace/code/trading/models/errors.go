package models

import "errors"

// Domain-specific errors for the trading service
var (
	// Proposal errors
	ErrProposalNotFound = errors.New("proposal not found")
	ErrProposalExpired  = errors.New("proposal has expired")
	ErrProposalUsed     = errors.New("proposal already used")

	// Validation errors
	ErrInvalidStake      = errors.New("invalid stake amount")
	ErrInvalidStakeMin   = errors.New("stake must be at least $1.00")
	ErrInvalidStakeMax   = errors.New("stake must not exceed $1000.00")
	ErrInvalidSeries     = errors.New("invalid series")
	ErrInvalidDirection  = errors.New("invalid direction")

	// Balance errors
	ErrInsufficientBalance = errors.New("insufficient balance")

	// Contract errors
	ErrContractNotFound = errors.New("contract not found")
	ErrAccessDenied     = errors.New("access denied")

	// Filter errors
	ErrInvalidDateRange    = errors.New("invalid date range")
	ErrLimitExceeded       = errors.New("limit exceeded maximum")
	ErrInvalidSeriesFilter = errors.New("invalid series filter")
	ErrInvalidResultFilter = errors.New("invalid result filter")

	// Account errors
	ErrAccountNotFound   = errors.New("account not found")
	ErrMissingAccountID  = errors.New("missing account_id parameter")

	// Internal errors
	ErrInternal = errors.New("internal server error")
)

// ErrorCode maps domain errors to error codes
var ErrorCode = map[error]string{
	ErrInvalidStake:        "ERR-TR-S1A",
	ErrInvalidStakeMin:     "ERR-TR-S1A",
	ErrInvalidStakeMax:     "ERR-TR-S1A",
	ErrInvalidSeries:       "ERR-TR-S2B",
	ErrInvalidDirection:    "ERR-TR-D1A",
	ErrProposalNotFound:    "ERR-TR-P3A",
	ErrProposalExpired:     "ERR-TR-P4B",
	ErrProposalUsed:        "ERR-TR-P5C",
	ErrInsufficientBalance: "ERR-TR-B1A",
	ErrInvalidDateRange:    "ERR-TR-F1A",
	ErrLimitExceeded:       "ERR-TR-F2B",
	ErrInvalidSeriesFilter: "ERR-TR-F3C",
	ErrInvalidResultFilter: "ERR-TR-F4D",
	ErrMissingAccountID:    "ERR-TR-A1A",
	ErrAccessDenied:        "ERR-TR-A2B",
	ErrContractNotFound:    "ERR-TR-C6A",
	ErrAccountNotFound:     "ERR-AC-N1A",
	ErrInternal:            "ERR-TR-X9Z",
}

// GetErrorCode returns the error code for a given error
func GetErrorCode(err error) string {
	if code, ok := ErrorCode[err]; ok {
		return code
	}
	return "ERR-TR-X9Z"
}
