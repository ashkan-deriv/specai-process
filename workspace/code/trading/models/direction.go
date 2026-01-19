package models

import (
	"database/sql/driver"
	"fmt"
)

// Direction represents the predicted price direction for a trade
type Direction string

const (
	DirectionUp   Direction = "up"
	DirectionDown Direction = "down"
)

// ParseDirection converts a string to a Direction enum
func ParseDirection(s string) (Direction, error) {
	switch s {
	case "up":
		return DirectionUp, nil
	case "down":
		return DirectionDown, nil
	default:
		return "", ErrInvalidDirection
	}
}

// String returns the string representation of the direction
func (d Direction) String() string {
	return string(d)
}

// IsValid checks if the direction is valid
func (d Direction) IsValid() bool {
	return d == DirectionUp || d == DirectionDown
}

// Value implements driver.Valuer for database storage
func (d Direction) Value() (driver.Value, error) {
	return string(d), nil
}

// Scan implements sql.Scanner for database retrieval
func (d *Direction) Scan(value interface{}) error {
	if value == nil {
		return ErrInvalidDirection
	}
	switch v := value.(type) {
	case []byte:
		*d = Direction(v)
	case string:
		*d = Direction(v)
	default:
		return fmt.Errorf("cannot scan type %T into Direction", value)
	}
	if !d.IsValid() {
		return ErrInvalidDirection
	}
	return nil
}
