// Package handlers provides HTTP request handling for the market service.
package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"github.com/swipegame/market/models"
	"github.com/swipegame/market/service"
)

// InstrumentHandler handles HTTP requests for instrument endpoints.
type InstrumentHandler struct {
	service service.InstrumentService
	db      *sqlx.DB
}

// NewInstrumentHandler creates a new instrument handler.
func NewInstrumentHandler(svc service.InstrumentService, db *sqlx.DB) *InstrumentHandler {
	return &InstrumentHandler{
		service: svc,
		db:      db,
	}
}

// RegisterRoutes registers all instrument routes with the Gin router.
func (h *InstrumentHandler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/v1")
	{
		v1.GET("/instruments", h.ListInstruments)
		v1.GET("/instruments/:symbol", h.GetInstrument)
	}

	// Health check endpoint
	r.GET("/health", h.Health)
}

// ListInstruments handles GET /v1/instruments
// API-MK-L4R: List all instruments
func (h *InstrumentHandler) ListInstruments(c *gin.Context) {
	// Parse active_only query parameter
	activeOnlyParam := c.DefaultQuery("active_only", "false")
	activeOnly := activeOnlyParam == "true"

	instruments, err := h.service.ListInstruments(c.Request.Context(), activeOnly)
	if err != nil {
		log.Error().Err(err).Msg("failed to list instruments")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: ErrorDetail{
				Code:    models.ErrCodeServerError,
				Message: "Internal server error",
				Details: "Unable to retrieve instruments",
			},
		})
		return
	}

	// Convert to response format
	responseInstruments := make([]InstrumentResponse, len(instruments))
	for i, inst := range instruments {
		responseInstruments[i] = toInstrumentResponse(inst)
	}

	c.JSON(http.StatusOK, InstrumentListResponse{
		Instruments: responseInstruments,
		Count:       len(responseInstruments),
	})
}

// GetInstrument handles GET /v1/instruments/:symbol
// API-MK-D7K: Get instrument by symbol
func (h *InstrumentHandler) GetInstrument(c *gin.Context) {
	symbol := c.Param("symbol")

	if symbol == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: ErrorDetail{
				Code:    models.ErrCodeBadRequest,
				Message: "Invalid request",
				Details: "Symbol parameter is required",
			},
		})
		return
	}

	instrument, err := h.service.GetInstrument(c.Request.Context(), symbol)
	if err != nil {
		if errors.Is(err, models.ErrInstrumentNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error: ErrorDetail{
					Code:    models.ErrCodeNotFound,
					Message: "Instrument not found",
					Details: "No instrument exists with symbol '" + symbol + "'",
				},
			})
			return
		}

		if errors.Is(err, models.ErrInvalidSymbol) {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: ErrorDetail{
					Code:    models.ErrCodeBadRequest,
					Message: "Invalid request",
					Details: "Invalid instrument symbol provided",
				},
			})
			return
		}

		log.Error().Err(err).Str("symbol", symbol).Msg("failed to get instrument")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: ErrorDetail{
				Code:    models.ErrCodeServerError,
				Message: "Internal server error",
				Details: "Unable to retrieve instrument",
			},
		})
		return
	}

	c.JSON(http.StatusOK, toInstrumentResponse(*instrument))
}

// Health handles GET /health
func (h *InstrumentHandler) Health(c *gin.Context) {
	// Check database connectivity
	if err := h.db.PingContext(c.Request.Context()); err != nil {
		log.Error().Err(err).Msg("health check failed: database ping failed")
		c.JSON(http.StatusServiceUnavailable, HealthResponse{
			Status:    "unhealthy",
			Service:   "market",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	c.JSON(http.StatusOK, HealthResponse{
		Status:    "healthy",
		Service:   "market",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// toInstrumentResponse converts a domain Instrument to an API response.
func toInstrumentResponse(inst models.Instrument) InstrumentResponse {
	return InstrumentResponse{
		Symbol:       inst.Symbol,
		Name:         inst.Name,
		Description:  inst.Description,
		Volatility:   toDecimalString(inst.Volatility),
		InitialValue: toDecimalString(inst.InitialValue),
		InterestRate: toDecimalString(inst.InterestRate),
		QuantoDrift:  toDecimalString(inst.QuantoDrift),
		Precision:    toDecimalString(inst.Precision),
		IsActive:     inst.IsActive,
		IsDefault:    inst.IsDefault,
	}
}
