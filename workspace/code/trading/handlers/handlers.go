// Package handlers provides HTTP request handling for the trading service.
package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
	"trading/config"
	"trading/models"
	"trading/service"
)

// Handler handles HTTP requests for the trading service
type Handler struct {
	service service.TradingService
	db      *sqlx.DB
	logger  zerolog.Logger
}

// New creates a new Handler instance
func New(svc service.TradingService, db *sqlx.DB, logger zerolog.Logger) *Handler {
	return &Handler{
		service: svc,
		db:      db,
		logger:  logger.With().Str("component", "handlers").Logger(),
	}
}

// RegisterRoutes registers all trading routes
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/v1")
	{
		// Proposal endpoints
		v1.POST("/accounts/:account_id/proposals", h.CreateProposal)
		v1.POST("/proposals/:proposal_id/execute", h.ExecuteTrade)

		// Contract endpoints
		v1.GET("/accounts/:account_id/contracts", h.ListContracts)
		v1.GET("/accounts/:account_id/summary", h.GetAccountSummary)
		v1.GET("/contracts/:contract_id", h.GetContract)
	}

	// Health endpoint
	r.GET("/health", h.Health)
}

// errorToHTTP maps domain errors to HTTP status codes
func errorToHTTP(err error) (int, string, string) {
	switch {
	case errors.Is(err, models.ErrInvalidStake),
		errors.Is(err, models.ErrInvalidStakeMin),
		errors.Is(err, models.ErrInvalidStakeMax):
		return http.StatusBadRequest, models.GetErrorCode(err), err.Error()

	case errors.Is(err, models.ErrInvalidSeries):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrInvalidSeries), err.Error()

	case errors.Is(err, models.ErrInvalidDirection):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrInvalidDirection), err.Error()

	case errors.Is(err, models.ErrProposalNotFound):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrProposalNotFound), err.Error()

	case errors.Is(err, models.ErrProposalExpired):
		return http.StatusGone, models.GetErrorCode(models.ErrProposalExpired), err.Error()

	case errors.Is(err, models.ErrProposalUsed):
		return http.StatusConflict, models.GetErrorCode(models.ErrProposalUsed), err.Error()

	case errors.Is(err, models.ErrInsufficientBalance):
		return http.StatusPaymentRequired, models.GetErrorCode(models.ErrInsufficientBalance), err.Error()

	case errors.Is(err, models.ErrInvalidDateRange):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrInvalidDateRange), err.Error()

	case errors.Is(err, models.ErrLimitExceeded):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrLimitExceeded), err.Error()

	case errors.Is(err, models.ErrInvalidSeriesFilter):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrInvalidSeriesFilter), err.Error()

	case errors.Is(err, models.ErrInvalidResultFilter):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrInvalidResultFilter), err.Error()

	case errors.Is(err, models.ErrMissingAccountID):
		return http.StatusBadRequest, models.GetErrorCode(models.ErrMissingAccountID), err.Error()

	case errors.Is(err, models.ErrAccessDenied):
		return http.StatusForbidden, models.GetErrorCode(models.ErrAccessDenied), err.Error()

	case errors.Is(err, models.ErrContractNotFound):
		return http.StatusNotFound, models.GetErrorCode(models.ErrContractNotFound), err.Error()

	case errors.Is(err, models.ErrAccountNotFound):
		return http.StatusNotFound, models.GetErrorCode(models.ErrAccountNotFound), err.Error()

	default:
		return http.StatusInternalServerError, models.GetErrorCode(models.ErrInternal), "internal server error"
	}
}

// respondError sends an error response
func (h *Handler) respondError(c *gin.Context, err error) {
	status, code, message := errorToHTTP(err)
	h.logger.Error().Err(err).Int("status", status).Str("code", code).Msg("request error")
	c.JSON(status, ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

// respondErrorWithDetails sends an error response with additional details
func (h *Handler) respondErrorWithDetails(c *gin.Context, err error, details string) {
	status, code, message := errorToHTTP(err)
	h.logger.Error().Err(err).Int("status", status).Str("code", code).Str("details", details).Msg("request error")
	c.JSON(status, ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// CreateProposal handles POST /v1/accounts/{account_id}/proposals
func (h *Handler) CreateProposal(c *gin.Context) {
	accountID := c.Param("account_id")
	if accountID == "" {
		h.respondError(c, models.ErrMissingAccountID)
		return
	}

	var req CreateProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondErrorWithDetails(c, models.ErrInvalidStake, err.Error())
		return
	}

	// Parse stake
	stake, err := decimal.NewFromString(req.Stake)
	if err != nil {
		h.respondErrorWithDetails(c, models.ErrInvalidStake, "stake must be a valid decimal number")
		return
	}

	// Validate series
	if !config.IsValidSeries(req.Series) {
		h.respondErrorWithDetails(c, models.ErrInvalidSeries, "series must be one of: Vol50, Vol100, Vol200, Vol300")
		return
	}

	proposal, err := h.service.CreateProposal(c.Request.Context(), accountID, stake, req.Series)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, proposal.ToDTO())
}

// ExecuteTrade handles POST /v1/proposals/{proposal_id}/execute
func (h *Handler) ExecuteTrade(c *gin.Context) {
	proposalID := c.Param("proposal_id")
	if proposalID == "" {
		h.respondError(c, models.ErrProposalNotFound)
		return
	}

	var req ExecuteTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondErrorWithDetails(c, models.ErrInvalidDirection, err.Error())
		return
	}

	// Parse direction
	direction, err := models.ParseDirection(req.Direction)
	if err != nil {
		h.respondErrorWithDetails(c, models.ErrInvalidDirection, "direction must be 'up' or 'down'")
		return
	}

	result, err := h.service.ExecuteTrade(c.Request.Context(), proposalID, direction)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result.ToDTO())
}

// ListContracts handles GET /v1/accounts/{account_id}/contracts
func (h *Handler) ListContracts(c *gin.Context) {
	accountID := c.Param("account_id")
	if accountID == "" {
		h.respondError(c, models.ErrMissingAccountID)
		return
	}

	var query ListContractsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.respondErrorWithDetails(c, models.ErrInvalidDateRange, err.Error())
		return
	}

	// Build filters
	filters := models.ContractFilters{
		Limit:  query.Limit,
		Offset: query.Offset,
	}

	// Parse date_from
	if query.DateFrom != "" {
		dateFrom, err := time.Parse("2006-01-02", query.DateFrom)
		if err != nil {
			h.respondErrorWithDetails(c, models.ErrInvalidDateRange, "date_from must be in YYYY-MM-DD format")
			return
		}
		filters.DateFrom = &dateFrom
	}

	// Parse date_to
	if query.DateTo != "" {
		dateTo, err := time.Parse("2006-01-02", query.DateTo)
		if err != nil {
			h.respondErrorWithDetails(c, models.ErrInvalidDateRange, "date_to must be in YYYY-MM-DD format")
			return
		}
		filters.DateTo = &dateTo
	}

	// Parse series filter
	if query.Series != "" {
		if !config.IsValidSeries(query.Series) {
			h.respondError(c, models.ErrInvalidSeriesFilter)
			return
		}
		filters.Series = &query.Series
	}

	// Parse result filter
	if query.Result != "" {
		result, err := models.ParseResult(query.Result)
		if err != nil {
			h.respondError(c, models.ErrInvalidResultFilter)
			return
		}
		filters.Result = &result
	}

	contractList, err := h.service.ListContracts(c.Request.Context(), accountID, filters)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, contractList.ToDTO())
}

// GetAccountSummary handles GET /v1/accounts/{account_id}/summary
func (h *Handler) GetAccountSummary(c *gin.Context) {
	accountID := c.Param("account_id")
	if accountID == "" {
		h.respondError(c, models.ErrMissingAccountID)
		return
	}

	summary, err := h.service.GetAccountSummary(c.Request.Context(), accountID)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, summary.ToDTO())
}

// GetContract handles GET /v1/contracts/{contract_id}
func (h *Handler) GetContract(c *gin.Context) {
	contractID := c.Param("contract_id")
	if contractID == "" {
		h.respondError(c, models.ErrContractNotFound)
		return
	}

	// Require account_id for ownership verification
	accountID := c.Query("account_id")
	if accountID == "" {
		h.respondError(c, models.ErrMissingAccountID)
		return
	}

	contract, err := h.service.GetContract(c.Request.Context(), contractID, accountID)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, contract.ToDetailDTO())
}

// Health handles GET /health
func (h *Handler) Health(c *gin.Context) {
	status := "healthy"
	dbStatus := "connected"

	// Check database connectivity
	if err := h.db.Ping(); err != nil {
		status = "unhealthy"
		dbStatus = "disconnected"
		h.logger.Error().Err(err).Msg("database health check failed")
	}

	response := HealthResponse{
		Status:    status,
		Service:   "trading",
		Database:  dbStatus,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
	}

	if status == "healthy" {
		c.JSON(http.StatusOK, response)
	} else {
		c.JSON(http.StatusServiceUnavailable, response)
	}
}
