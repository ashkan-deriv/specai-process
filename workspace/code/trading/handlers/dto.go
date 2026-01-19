package handlers

// CreateProposalRequest is the request body for creating a proposal
type CreateProposalRequest struct {
	Stake  string `json:"stake" binding:"required"`
	Series string `json:"series" binding:"required"`
}

// ExecuteTradeRequest is the request body for executing a trade
type ExecuteTradeRequest struct {
	Direction string `json:"direction" binding:"required"`
}

// ListContractsQuery contains query parameters for listing contracts
type ListContractsQuery struct {
	DateFrom string `form:"date_from"`
	DateTo   string `form:"date_to"`
	Series   string `form:"series"`
	Result   string `form:"result"`
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
}

// ErrorResponse is the standard error response format
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error information
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// HealthResponse is the health check response format
type HealthResponse struct {
	Status       string            `json:"status"`
	Service      string            `json:"service"`
	Database     string            `json:"database"`
	Dependencies map[string]string `json:"dependencies,omitempty"`
	Timestamp    string            `json:"timestamp"`
}
