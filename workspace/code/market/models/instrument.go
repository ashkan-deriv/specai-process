// Package models defines domain entities for the market service.
package models

import (
	"github.com/shopspring/decimal"
)

// Instrument represents a tradeable volatility instrument with GBM parameters.
// This is a reference data entity seeded at application startup.
type Instrument struct {
	Symbol       string          `db:"symbol" json:"symbol"`
	Name         string          `db:"name" json:"name"`
	Description  string          `db:"description" json:"description"`
	Volatility   decimal.Decimal `db:"volatility" json:"volatility"`
	InitialValue decimal.Decimal `db:"initial_value" json:"initial_value"`
	InterestRate decimal.Decimal `db:"interest_rate" json:"interest_rate"`
	QuantoDrift  decimal.Decimal `db:"quanto_drift" json:"quanto_drift"`
	Precision    decimal.Decimal `db:"precision" json:"precision"`
	IsActive     bool            `db:"is_active" json:"is_active"`
	IsDefault    bool            `db:"is_default" json:"is_default"`
}

// InstrumentParams contains the GBM parameters for price series generation.
// Used by the trading module to generate price movements.
type InstrumentParams struct {
	Symbol       string
	Volatility   decimal.Decimal
	InitialValue decimal.Decimal
	InterestRate decimal.Decimal
	QuantoDrift  decimal.Decimal
	Precision    decimal.Decimal
}

// ToParams converts an Instrument to InstrumentParams for the internal API.
func (i *Instrument) ToParams() *InstrumentParams {
	return &InstrumentParams{
		Symbol:       i.Symbol,
		Volatility:   i.Volatility,
		InitialValue: i.InitialValue,
		InterestRate: i.InterestRate,
		QuantoDrift:  i.QuantoDrift,
		Precision:    i.Precision,
	}
}
