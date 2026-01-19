// Package handlers provides HTTP request handling for the market service.
package handlers

import (
	"github.com/shopspring/decimal"
)

// InstrumentResponse represents a single instrument in API responses.
type InstrumentResponse struct {
	Symbol       string `json:"symbol"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Volatility   string `json:"volatility"`
	InitialValue string `json:"initial_value"`
	InterestRate string `json:"interest_rate"`
	QuantoDrift  string `json:"quanto_drift"`
	Precision    string `json:"precision"`
	IsActive     bool   `json:"is_active"`
	IsDefault    bool   `json:"is_default"`
}

// InstrumentListResponse represents the response for listing instruments.
type InstrumentListResponse struct {
	Instruments []InstrumentResponse `json:"instruments"`
	Count       int                  `json:"count"`
}

// ErrorDetail represents the error details in an error response.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// ErrorResponse represents a standard error response.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Timestamp string `json:"timestamp"`
}

// toDecimalString converts a decimal.Decimal to a string representation.
func toDecimalString(d decimal.Decimal) string {
	return d.String()
}
