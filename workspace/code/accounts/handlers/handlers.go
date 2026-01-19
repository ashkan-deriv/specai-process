// Package handlers provides HTTP request handling for the accounts service.
package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
	"github.com/swipegame/accounts/models"
	"github.com/swipegame/accounts/service"
)

// Handler contains all HTTP handlers for the accounts service.
type Handler struct {
	svc    service.AccountService
	db     *sqlx.DB
	logger zerolog.Logger
}

// New creates a new Handler instance.
func New(svc service.AccountService, db *sqlx.DB, logger zerolog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		db:     db,
		logger: logger.With().Str("component", "handlers").Logger(),
	}
}

// RegisterRoutes registers all routes with the Gin router.
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/v1")
	{
		// Account endpoints
		v1.POST("/accounts", h.CreateAccount)
		v1.GET("/accounts/:account_id", h.GetAccount)
		v1.POST("/accounts/:account_id/deposit", h.Deposit)
		v1.POST("/accounts/:account_id/withdraw", h.Withdraw)
	}

	// Health check
	r.GET("/health", h.Health)
}

// Health handles the health check endpoint.
func (h *Handler) Health(c *gin.Context) {
	dbStatus := "connected"
	if err := h.db.Ping(); err != nil {
		dbStatus = "disconnected"
		h.logger.Error().Err(err).Msg("database health check failed")
	}

	status := "healthy"
	if dbStatus != "connected" {
		status = "unhealthy"
	}

	c.JSON(http.StatusOK, HealthResponse{
		Status:    status,
		Database:  dbStatus,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
	})
}

// CreateAccount handles POST /v1/accounts.
func (h *Handler) CreateAccount(c *gin.Context) {
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, http.StatusBadRequest, models.ErrCodeInvalidCurrency, "Invalid request body", nil)
		return
	}

	account, err := h.svc.CreateAccount(c.Request.Context(), req.Currency, req.ExternalID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, ToAccountResponse(account))
}

// GetAccount handles GET /v1/accounts/:account_id.
func (h *Handler) GetAccount(c *gin.Context) {
	accountID := c.Param("account_id")

	account, err := h.svc.GetAccount(c.Request.Context(), accountID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, ToAccountResponse(account))
}

// Deposit handles POST /v1/accounts/:account_id/deposit.
func (h *Handler) Deposit(c *gin.Context) {
	accountID := c.Param("account_id")

	var req DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, http.StatusBadRequest, models.ErrCodeInvalidAmount, "Invalid request body", nil)
		return
	}

	// Parse amount
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		h.respondWithError(c, http.StatusBadRequest, models.ErrCodeInvalidAmount, "Invalid amount format", nil)
		return
	}

	tx, err := h.svc.Deposit(c.Request.Context(), accountID, amount, req.IdempotencyKey)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, ToTransactionResponse(tx))
}

// Withdraw handles POST /v1/accounts/:account_id/withdraw.
func (h *Handler) Withdraw(c *gin.Context) {
	accountID := c.Param("account_id")

	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, http.StatusBadRequest, models.ErrCodeInvalidAmount, "Invalid request body", nil)
		return
	}

	// Parse amount
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		h.respondWithError(c, http.StatusBadRequest, models.ErrCodeInvalidAmount, "Invalid amount format", nil)
		return
	}

	tx, err := h.svc.Withdraw(c.Request.Context(), accountID, amount, req.IdempotencyKey)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, ToTransactionResponse(tx))
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(c *gin.Context, err error) {
	code := models.GetErrorCode(err)

	var status int
	var message string

	switch {
	case errors.Is(err, models.ErrAccountNotFound):
		status = http.StatusNotFound
		message = "Account not found"
	case errors.Is(err, models.ErrInsufficientBalance):
		status = http.StatusPaymentRequired
		message = "Insufficient balance"
	case errors.Is(err, models.ErrInvalidCurrency):
		status = http.StatusBadRequest
		message = "Invalid currency code"
	case errors.Is(err, models.ErrInvalidAmount), errors.Is(err, models.ErrAmountTooLarge), errors.Is(err, models.ErrAmountNonPositive):
		status = http.StatusBadRequest
		message = "Invalid amount format"
	case errors.Is(err, models.ErrInvalidIdempotencyKey):
		status = http.StatusBadRequest
		message = "Invalid idempotency key format"
	case errors.Is(err, models.ErrIdempotencyConflict):
		status = http.StatusConflict
		message = "Idempotency key already used for different operation"
	case errors.Is(err, models.ErrExternalIDTooLong):
		status = http.StatusBadRequest
		message = "External ID exceeds maximum length"
	default:
		status = http.StatusInternalServerError
		message = "Internal server error"
		h.logger.Error().Err(err).Msg("internal error")
	}

	h.respondWithError(c, status, code, message, nil)
}

// respondWithError sends a standardized error response.
func (h *Handler) respondWithError(c *gin.Context, status int, code models.ErrorCode, message string, details map[string]string) {
	c.JSON(status, NewErrorResponse(code, message, details))
}
