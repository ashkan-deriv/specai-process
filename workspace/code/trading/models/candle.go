package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"github.com/shopspring/decimal"
)

// Candle represents a single OHLC candlestick
type Candle struct {
	Open  decimal.Decimal `json:"open"`
	High  decimal.Decimal `json:"high"`
	Low   decimal.Decimal `json:"low"`
	Close decimal.Decimal `json:"close"`
}

// NewCandle creates a new Candle from decimal values
func NewCandle(open, high, low, close decimal.Decimal) Candle {
	return Candle{
		Open:  open,
		High:  high,
		Low:   low,
		Close: close,
	}
}

// CandleArray is a slice of Candle that implements SQL driver interfaces
type CandleArray []Candle

// Value implements driver.Valuer for database storage (JSONB)
func (c CandleArray) Value() (driver.Value, error) {
	if c == nil {
		return nil, nil
	}
	return json.Marshal(c)
}

// Scan implements sql.Scanner for database retrieval (JSONB)
func (c *CandleArray) Scan(value interface{}) error {
	if value == nil {
		*c = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, c)
}

// CandleDTO is used for JSON serialization with string values
type CandleDTO struct {
	Open  string `json:"open"`
	High  string `json:"high"`
	Low   string `json:"low"`
	Close string `json:"close"`
}

// ToDTO converts a Candle to CandleDTO
func (c *Candle) ToDTO() CandleDTO {
	return CandleDTO{
		Open:  c.Open.StringFixed(3),
		High:  c.High.StringFixed(3),
		Low:   c.Low.StringFixed(3),
		Close: c.Close.StringFixed(3),
	}
}

// CandlesToDTOs converts a slice of Candles to CandleDTOs
func CandlesToDTOs(candles []Candle) []CandleDTO {
	dtos := make([]CandleDTO, len(candles))
	for i, c := range candles {
		dtos[i] = c.ToDTO()
	}
	return dtos
}

// GetLastClose returns the close price of the last candle in the array
func (c CandleArray) GetLastClose() decimal.Decimal {
	if len(c) == 0 {
		return decimal.Zero
	}
	return c[len(c)-1].Close
}
