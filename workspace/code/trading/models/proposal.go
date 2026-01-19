package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Proposal represents a trade proposal awaiting execution
type Proposal struct {
	ID             string          `db:"id"`
	AccountID      string          `db:"account_id"`
	Stake          decimal.Decimal `db:"stake"`
	Series         string          `db:"series"`
	Payout         decimal.Decimal `db:"payout"`
	Candles        CandleArray     `db:"candles"`
	ReferenceClose decimal.Decimal `db:"reference_close"`
	ExpiresAt      time.Time       `db:"expires_at"`
	CreatedAt      time.Time       `db:"created_at"`
}

// IsExpired checks if the proposal has expired
func (p *Proposal) IsExpired() bool {
	return time.Now().UTC().After(p.ExpiresAt)
}

// TimeUntilExpiry returns the duration until the proposal expires
func (p *Proposal) TimeUntilExpiry() time.Duration {
	return time.Until(p.ExpiresAt)
}

// ProposalDTO is the response format for a proposal
type ProposalDTO struct {
	ProposalID     string      `json:"proposal_id"`
	AccountID      string      `json:"account_id"`
	Stake          string      `json:"stake"`
	Series         string      `json:"series"`
	Payout         string      `json:"payout"`
	ExpiresAt      string      `json:"expires_at"`
	Candles        []CandleDTO `json:"candles"`
	ReferenceClose string      `json:"reference_close"`
	CreatedAt      string      `json:"created_at"`
}

// ToDTO converts a Proposal to ProposalDTO
func (p *Proposal) ToDTO() *ProposalDTO {
	return &ProposalDTO{
		ProposalID:     p.ID,
		AccountID:      p.AccountID,
		Stake:          p.Stake.StringFixed(2),
		Series:         p.Series,
		Payout:         p.Payout.StringFixed(2),
		ExpiresAt:      p.ExpiresAt.UTC().Format(time.RFC3339Nano),
		Candles:        CandlesToDTOs(p.Candles),
		ReferenceClose: p.ReferenceClose.StringFixed(3),
		CreatedAt:      p.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}
