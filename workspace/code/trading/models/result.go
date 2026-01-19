package models

import (
	"database/sql/driver"
	"fmt"
)

// Result represents the outcome of a trade
type Result string

const (
	ResultWon  Result = "won"
	ResultLost Result = "lost"
)

// ParseResult converts a string to a Result enum
func ParseResult(s string) (Result, error) {
	switch s {
	case "won":
		return ResultWon, nil
	case "lost":
		return ResultLost, nil
	default:
		return "", ErrInvalidResultFilter
	}
}

// String returns the string representation of the result
func (r Result) String() string {
	return string(r)
}

// IsValid checks if the result is valid
func (r Result) IsValid() bool {
	return r == ResultWon || r == ResultLost
}

// Value implements driver.Valuer for database storage
func (r Result) Value() (driver.Value, error) {
	return string(r), nil
}

// Scan implements sql.Scanner for database retrieval
func (r *Result) Scan(value interface{}) error {
	if value == nil {
		return ErrInvalidResultFilter
	}
	switch v := value.(type) {
	case []byte:
		*r = Result(v)
	case string:
		*r = Result(v)
	default:
		return fmt.Errorf("cannot scan type %T into Result", value)
	}
	if !r.IsValid() {
		return ErrInvalidResultFilter
	}
	return nil
}
