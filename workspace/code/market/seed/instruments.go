// Package seed provides initial data seeding for the market service.
package seed

import (
	"github.com/shopspring/decimal"
	"github.com/swipegame/market/models"
)

// DefaultInstruments contains the four predefined volatility instruments.
// These are seeded at application startup using upsert logic.
var DefaultInstruments = []models.Instrument{
	{
		Symbol:       "Vol50",
		Name:         "Volatility 50 Index",
		Description:  "Low volatility synthetic index with 50% annual volatility",
		Volatility:   decimal.NewFromFloat(0.50),
		InitialValue: decimal.NewFromInt(10000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    decimal.NewFromFloat(0.001),
		IsActive:     true,
		IsDefault:    false,
	},
	{
		Symbol:       "Vol100",
		Name:         "Volatility 100 Index",
		Description:  "Standard volatility synthetic index with 100% annual volatility",
		Volatility:   decimal.NewFromFloat(1.00),
		InitialValue: decimal.NewFromInt(50000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    decimal.NewFromFloat(0.001),
		IsActive:     true,
		IsDefault:    true,
	},
	{
		Symbol:       "Vol200",
		Name:         "Volatility 200 Index",
		Description:  "High volatility synthetic index with 200% annual volatility",
		Volatility:   decimal.NewFromFloat(2.00),
		InitialValue: decimal.NewFromInt(100000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    decimal.NewFromFloat(0.001),
		IsActive:     true,
		IsDefault:    false,
	},
	{
		Symbol:       "Vol300",
		Name:         "Volatility 300 Index",
		Description:  "Extreme volatility synthetic index with 300% annual volatility",
		Volatility:   decimal.NewFromFloat(3.00),
		InitialValue: decimal.NewFromInt(200000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    decimal.NewFromFloat(0.001),
		IsActive:     true,
		IsDefault:    false,
	},
}
