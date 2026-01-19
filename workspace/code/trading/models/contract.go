package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Contract represents an executed trade
type Contract struct {
	ID                  string          `db:"id"`
	AccountID           string          `db:"account_id"`
	ProposalID          string          `db:"proposal_id"`
	Stake               decimal.Decimal `db:"stake"`
	Series              string          `db:"series"`
	Direction           Direction       `db:"direction"`
	Result              Result          `db:"result"`
	Payout              decimal.Decimal `db:"payout"`
	Profit              decimal.Decimal `db:"profit"`
	ReferenceClose      decimal.Decimal `db:"reference_close"`
	ExitClose           decimal.Decimal `db:"exit_close"`
	SnapshotCandles     CandleArray     `db:"snapshot_candles"`
	ContinuationCandles CandleArray     `db:"continuation_candles"`
	CreatedAt           time.Time       `db:"created_at"`
	ExecutedAt          time.Time       `db:"executed_at"`
}

// TradeResult is returned after executing a trade
type TradeResult struct {
	Contract     *Contract
	BalanceAfter decimal.Decimal
}

// TradeResultDTO is the response format for a trade execution
type TradeResultDTO struct {
	ContractID          string      `json:"contract_id"`
	AccountID           string      `json:"account_id"`
	ProposalID          string      `json:"proposal_id"`
	Stake               string      `json:"stake"`
	Series              string      `json:"series"`
	Direction           string      `json:"direction"`
	Result              string      `json:"result"`
	Payout              string      `json:"payout"`
	Profit              string      `json:"profit"`
	ReferenceClose      string      `json:"reference_close"`
	ExitClose           string      `json:"exit_close"`
	ContinuationCandles []CandleDTO `json:"continuation_candles"`
	BalanceAfter        string      `json:"balance_after"`
	ExecutedAt          string      `json:"executed_at"`
}

// ToTradeResultDTO converts a TradeResult to TradeResultDTO
func (tr *TradeResult) ToDTO() *TradeResultDTO {
	return &TradeResultDTO{
		ContractID:          tr.Contract.ID,
		AccountID:           tr.Contract.AccountID,
		ProposalID:          tr.Contract.ProposalID,
		Stake:               tr.Contract.Stake.StringFixed(2),
		Series:              tr.Contract.Series,
		Direction:           tr.Contract.Direction.String(),
		Result:              tr.Contract.Result.String(),
		Payout:              tr.Contract.Payout.StringFixed(2),
		Profit:              tr.Contract.Profit.StringFixed(2),
		ReferenceClose:      tr.Contract.ReferenceClose.StringFixed(3),
		ExitClose:           tr.Contract.ExitClose.StringFixed(3),
		ContinuationCandles: CandlesToDTOs(tr.Contract.ContinuationCandles),
		BalanceAfter:        tr.BalanceAfter.StringFixed(2),
		ExecutedAt:          tr.Contract.ExecutedAt.UTC().Format(time.RFC3339Nano),
	}
}

// ContractSummary is a lightweight representation for list views
type ContractSummary struct {
	ID         string          `db:"id"`
	Stake      decimal.Decimal `db:"stake"`
	Series     string          `db:"series"`
	Direction  Direction       `db:"direction"`
	Result     Result          `db:"result"`
	Payout     decimal.Decimal `db:"payout"`
	Profit     decimal.Decimal `db:"profit"`
	ExecutedAt time.Time       `db:"executed_at"`
}

// ContractSummaryDTO is the response format for contract list items
type ContractSummaryDTO struct {
	ContractID string `json:"contract_id"`
	Stake      string `json:"stake"`
	Series     string `json:"series"`
	Direction  string `json:"direction"`
	Result     string `json:"result"`
	Payout     string `json:"payout"`
	Profit     string `json:"profit"`
	ExecutedAt string `json:"executed_at"`
}

// ToDTO converts ContractSummary to ContractSummaryDTO
func (cs *ContractSummary) ToDTO() *ContractSummaryDTO {
	return &ContractSummaryDTO{
		ContractID: cs.ID,
		Stake:      cs.Stake.StringFixed(2),
		Series:     cs.Series,
		Direction:  cs.Direction.String(),
		Result:     cs.Result.String(),
		Payout:     cs.Payout.StringFixed(2),
		Profit:     cs.Profit.StringFixed(2),
		ExecutedAt: cs.ExecutedAt.UTC().Format(time.RFC3339Nano),
	}
}

// ContractList holds a paginated list of contracts
type ContractList struct {
	Contracts  []ContractSummary
	Total      int
	Limit      int
	Offset     int
}

// ContractListDTO is the response format for contract list
type ContractListDTO struct {
	Contracts  []ContractSummaryDTO `json:"contracts"`
	Pagination PaginationDTO        `json:"pagination"`
}

// PaginationDTO holds pagination metadata
type PaginationDTO struct {
	Total   int  `json:"total"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasMore bool `json:"has_more"`
}

// ToDTO converts ContractList to ContractListDTO
func (cl *ContractList) ToDTO() *ContractListDTO {
	dtos := make([]ContractSummaryDTO, len(cl.Contracts))
	for i, c := range cl.Contracts {
		dtos[i] = *c.ToDTO()
	}
	return &ContractListDTO{
		Contracts: dtos,
		Pagination: PaginationDTO{
			Total:   cl.Total,
			Limit:   cl.Limit,
			Offset:  cl.Offset,
			HasMore: cl.Offset+len(cl.Contracts) < cl.Total,
		},
	}
}

// ContractDetail is the full contract representation
type ContractDetailDTO struct {
	ContractID          string      `json:"contract_id"`
	AccountID           string      `json:"account_id"`
	ProposalID          string      `json:"proposal_id"`
	Stake               string      `json:"stake"`
	Series              string      `json:"series"`
	Direction           string      `json:"direction"`
	Result              string      `json:"result"`
	Payout              string      `json:"payout"`
	Profit              string      `json:"profit"`
	ReferenceClose      string      `json:"reference_close"`
	ExitClose           string      `json:"exit_close"`
	SnapshotCandles     []CandleDTO `json:"snapshot_candles"`
	ContinuationCandles []CandleDTO `json:"continuation_candles"`
	CreatedAt           string      `json:"created_at"`
	ExecutedAt          string      `json:"executed_at"`
}

// ToDetailDTO converts Contract to ContractDetailDTO
func (c *Contract) ToDetailDTO() *ContractDetailDTO {
	return &ContractDetailDTO{
		ContractID:          c.ID,
		AccountID:           c.AccountID,
		ProposalID:          c.ProposalID,
		Stake:               c.Stake.StringFixed(2),
		Series:              c.Series,
		Direction:           c.Direction.String(),
		Result:              c.Result.String(),
		Payout:              c.Payout.StringFixed(2),
		Profit:              c.Profit.StringFixed(2),
		ReferenceClose:      c.ReferenceClose.StringFixed(3),
		ExitClose:           c.ExitClose.StringFixed(3),
		SnapshotCandles:     CandlesToDTOs(c.SnapshotCandles),
		ContinuationCandles: CandlesToDTOs(c.ContinuationCandles),
		CreatedAt:           c.CreatedAt.UTC().Format(time.RFC3339Nano),
		ExecutedAt:          c.ExecutedAt.UTC().Format(time.RFC3339Nano),
	}
}

// AccountSummary holds aggregated trading statistics
type AccountSummary struct {
	AccountID     string
	TotalTrades   int
	TotalWins     int
	TotalLosses   int
	WinRate       decimal.Decimal
	TotalStaked   decimal.Decimal
	TotalPayout   decimal.Decimal
	NetProfit     decimal.Decimal
	LargestWin    decimal.Decimal
	LargestLoss   decimal.Decimal
	CurrentStreak int
	StreakType    string // "win" or "loss"
	CalculatedAt  time.Time
}

// AccountSummaryDTO is the response format for account statistics
type AccountSummaryDTO struct {
	AccountID     string `json:"account_id"`
	TotalTrades   int    `json:"total_trades"`
	TotalWins     int    `json:"total_wins"`
	TotalLosses   int    `json:"total_losses"`
	WinRate       string `json:"win_rate"`
	TotalStaked   string `json:"total_staked"`
	TotalPayout   string `json:"total_payout"`
	NetProfit     string `json:"net_profit"`
	LargestWin    string `json:"largest_win"`
	LargestLoss   string `json:"largest_loss"`
	CurrentStreak int    `json:"current_streak"`
	StreakType    string `json:"streak_type"`
	CalculatedAt  string `json:"calculated_at"`
}

// ToDTO converts AccountSummary to AccountSummaryDTO
func (as *AccountSummary) ToDTO() *AccountSummaryDTO {
	return &AccountSummaryDTO{
		AccountID:     as.AccountID,
		TotalTrades:   as.TotalTrades,
		TotalWins:     as.TotalWins,
		TotalLosses:   as.TotalLosses,
		WinRate:       as.WinRate.StringFixed(2),
		TotalStaked:   as.TotalStaked.StringFixed(2),
		TotalPayout:   as.TotalPayout.StringFixed(2),
		NetProfit:     as.NetProfit.StringFixed(2),
		LargestWin:    as.LargestWin.StringFixed(2),
		LargestLoss:   as.LargestLoss.StringFixed(2),
		CurrentStreak: as.CurrentStreak,
		StreakType:    as.StreakType,
		CalculatedAt:  as.CalculatedAt.UTC().Format(time.RFC3339Nano),
	}
}

// ContractFilters holds filter options for listing contracts
type ContractFilters struct {
	DateFrom *time.Time
	DateTo   *time.Time
	Series   *string
	Result   *Result
	Limit    int
	Offset   int
}
