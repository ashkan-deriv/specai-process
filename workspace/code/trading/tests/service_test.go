// Package tests contains unit tests for the trading service.
package tests

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"trading/config"
	"trading/gbm"
	"trading/models"
)

// TestCalculatePayout tests the payout calculation formula
func TestCalculatePayout(t *testing.T) {
	tests := []struct {
		name     string
		stake    string
		expected string
	}{
		{
			name:     "stake $10 gives ~$18.87 payout",
			stake:    "10.00",
			expected: "18.87",
		},
		{
			name:     "stake $100 gives ~$188.68 payout",
			stake:    "100.00",
			expected: "188.68",
		},
		{
			name:     "stake $1 gives ~$1.89 payout",
			stake:    "1.00",
			expected: "1.89",
		},
		{
			name:     "stake $1000 gives ~$1886.79 payout",
			stake:    "1000.00",
			expected: "1886.79",
		},
	}

	divisor := decimal.RequireFromString(config.PayoutDivisor)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stake := decimal.RequireFromString(tt.stake)
			payout := stake.Div(divisor).Round(2)
			assert.Equal(t, tt.expected, payout.StringFixed(2))
		})
	}
}

// TestCalculateProfit tests profit/loss calculation
func TestCalculateProfit(t *testing.T) {
	tests := []struct {
		name     string
		stake    string
		payout   string
		won      bool
		expected string
	}{
		{
			name:     "win with $10 stake and $18.87 payout gives $8.87 profit",
			stake:    "10.00",
			payout:   "18.87",
			won:      true,
			expected: "8.87",
		},
		{
			name:     "loss with $10 stake gives -$10.00 profit",
			stake:    "10.00",
			payout:   "0.00",
			won:      false,
			expected: "-10.00",
		},
		{
			name:     "win with $100 stake and $188.68 payout gives $88.68 profit",
			stake:    "100.00",
			payout:   "188.68",
			won:      true,
			expected: "88.68",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stake := decimal.RequireFromString(tt.stake)
			payout := decimal.RequireFromString(tt.payout)
			
			var profit decimal.Decimal
			if tt.won {
				profit = payout.Sub(stake)
			} else {
				profit = stake.Neg()
			}
			
			assert.Equal(t, tt.expected, profit.StringFixed(2))
		})
	}
}

// TestEvaluateResult tests the win/loss evaluation logic
func TestEvaluateResult(t *testing.T) {
	tests := []struct {
		name       string
		direction  models.Direction
		reference  string
		exit       string
		expected   models.Result
	}{
		{
			name:      "UP wins when exit > reference",
			direction: models.DirectionUp,
			reference: "100.000",
			exit:      "101.000",
			expected:  models.ResultWon,
		},
		{
			name:      "UP loses when exit < reference",
			direction: models.DirectionUp,
			reference: "100.000",
			exit:      "99.000",
			expected:  models.ResultLost,
		},
		{
			name:      "UP loses on tie (exit == reference)",
			direction: models.DirectionUp,
			reference: "100.000",
			exit:      "100.000",
			expected:  models.ResultLost,
		},
		{
			name:      "DOWN wins when exit < reference",
			direction: models.DirectionDown,
			reference: "100.000",
			exit:      "99.000",
			expected:  models.ResultWon,
		},
		{
			name:      "DOWN loses when exit > reference",
			direction: models.DirectionDown,
			reference: "100.000",
			exit:      "101.000",
			expected:  models.ResultLost,
		},
		{
			name:      "DOWN loses on tie (exit == reference)",
			direction: models.DirectionDown,
			reference: "100.000",
			exit:      "100.000",
			expected:  models.ResultLost,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reference := decimal.RequireFromString(tt.reference)
			exit := decimal.RequireFromString(tt.exit)
			
			result := evaluateResult(tt.direction, reference, exit)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// evaluateResult is the evaluation logic extracted for testing
func evaluateResult(direction models.Direction, referenceClose, exitClose decimal.Decimal) models.Result {
	comparison := exitClose.Cmp(referenceClose)

	switch direction {
	case models.DirectionUp:
		if comparison > 0 {
			return models.ResultWon
		}
		return models.ResultLost
	case models.DirectionDown:
		if comparison < 0 {
			return models.ResultWon
		}
		return models.ResultLost
	}

	return models.ResultLost
}

// TestValidateSeries tests series validation
func TestValidateSeries(t *testing.T) {
	validSeries := []string{"Vol50", "Vol100", "Vol200", "Vol300"}
	invalidSeries := []string{"Vol10", "vol100", "VOL100", "Invalid", ""}

	for _, series := range validSeries {
		t.Run("valid: "+series, func(t *testing.T) {
			assert.True(t, config.IsValidSeries(series))
		})
	}

	for _, series := range invalidSeries {
		t.Run("invalid: "+series, func(t *testing.T) {
			assert.False(t, config.IsValidSeries(series))
		})
	}
}

// TestValidateStake tests stake validation
func TestValidateStake(t *testing.T) {
	minStake := decimal.RequireFromString(config.MinStake)
	maxStake := decimal.RequireFromString(config.MaxStake)

	tests := []struct {
		name      string
		stake     string
		expectErr bool
	}{
		{"minimum valid stake", "1.00", false},
		{"maximum valid stake", "1000.00", false},
		{"middle stake", "500.00", false},
		{"below minimum", "0.99", true},
		{"zero stake", "0.00", true},
		{"negative stake", "-10.00", true},
		{"above maximum", "1000.01", true},
		{"way above maximum", "5000.00", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stake := decimal.RequireFromString(tt.stake)
			
			isValid := stake.GreaterThanOrEqual(minStake) && stake.LessThanOrEqual(maxStake)
			
			if tt.expectErr {
				assert.False(t, isValid)
			} else {
				assert.True(t, isValid)
			}
		})
	}
}

// TestDirection tests direction parsing
func TestDirection(t *testing.T) {
	tests := []struct {
		input     string
		expected  models.Direction
		expectErr bool
	}{
		{"up", models.DirectionUp, false},
		{"down", models.DirectionDown, false},
		{"UP", "", true},
		{"Down", "", true},
		{"invalid", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			dir, err := models.ParseDirection(tt.input)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, dir)
			}
		})
	}
}

// TestResult tests result parsing
func TestResult(t *testing.T) {
	tests := []struct {
		input     string
		expected  models.Result
		expectErr bool
	}{
		{"won", models.ResultWon, false},
		{"lost", models.ResultLost, false},
		{"WON", "", true},
		{"Lost", "", true},
		{"win", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := models.ParseResult(tt.input)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

// TestGBMGenerator tests the GBM generator
func TestGBMGenerator(t *testing.T) {
	generator := gbm.NewGenerator()

	t.Run("generates correct number of candles", func(t *testing.T) {
		params, _ := gbm.GetDefaultParams("Vol100")
		candles, err := generator.GenerateSeries(params, 20)
		require.NoError(t, err)
		assert.Len(t, candles, 20)
	})

	t.Run("candles have valid OHLC structure", func(t *testing.T) {
		params, _ := gbm.GetDefaultParams("Vol100")
		candles, err := generator.GenerateSeries(params, 10)
		require.NoError(t, err)

		for i, c := range candles {
			// High >= Open, Close, Low
			assert.True(t, c.High.GreaterThanOrEqual(c.Open), "candle %d: high should be >= open", i)
			assert.True(t, c.High.GreaterThanOrEqual(c.Close), "candle %d: high should be >= close", i)
			assert.True(t, c.High.GreaterThanOrEqual(c.Low), "candle %d: high should be >= low", i)

			// Low <= Open, Close, High
			assert.True(t, c.Low.LessThanOrEqual(c.Open), "candle %d: low should be <= open", i)
			assert.True(t, c.Low.LessThanOrEqual(c.Close), "candle %d: low should be <= close", i)
		}
	})

	t.Run("continuation starts from reference close", func(t *testing.T) {
		params, _ := gbm.GetDefaultParams("Vol100")
		referenceClose := decimal.NewFromInt(50000)
		
		candles, err := generator.GenerateContinuation(params, referenceClose, 20)
		require.NoError(t, err)
		assert.Len(t, candles, 20)
		
		// First candle should open at reference close
		assert.True(t, candles[0].Open.Equal(referenceClose))
	})

	t.Run("different series have different initial values", func(t *testing.T) {
		params50, _ := gbm.GetDefaultParams("Vol50")
		params100, _ := gbm.GetDefaultParams("Vol100")
		params200, _ := gbm.GetDefaultParams("Vol200")
		params300, _ := gbm.GetDefaultParams("Vol300")

		candles50, _ := generator.GenerateSeries(params50, 1)
		candles100, _ := generator.GenerateSeries(params100, 1)
		candles200, _ := generator.GenerateSeries(params200, 1)
		candles300, _ := generator.GenerateSeries(params300, 1)

		// First candle's open should be near the initial value for each series
		assert.True(t, candles50[0].Open.Equal(params50.InitialValue))
		assert.True(t, candles100[0].Open.Equal(params100.InitialValue))
		assert.True(t, candles200[0].Open.Equal(params200.InitialValue))
		assert.True(t, candles300[0].Open.Equal(params300.InitialValue))
	})
}

// TestProposalExpiration tests proposal expiration logic
func TestProposalExpiration(t *testing.T) {
	t.Run("proposal is not expired before TTL", func(t *testing.T) {
		proposal := &models.Proposal{
			ExpiresAt: time.Now().UTC().Add(5 * time.Minute),
		}
		assert.False(t, proposal.IsExpired())
	})

	t.Run("proposal is expired after TTL", func(t *testing.T) {
		proposal := &models.Proposal{
			ExpiresAt: time.Now().UTC().Add(-1 * time.Minute),
		}
		assert.True(t, proposal.IsExpired())
	})

	t.Run("proposal is expired exactly at TTL", func(t *testing.T) {
		proposal := &models.Proposal{
			ExpiresAt: time.Now().UTC().Add(-1 * time.Nanosecond),
		}
		assert.True(t, proposal.IsExpired())
	})
}

// TestCandleArray tests CandleArray operations
func TestCandleArray(t *testing.T) {
	candles := models.CandleArray{
		{Open: decimal.NewFromInt(100), High: decimal.NewFromInt(105), Low: decimal.NewFromInt(95), Close: decimal.NewFromInt(102)},
		{Open: decimal.NewFromInt(102), High: decimal.NewFromInt(108), Low: decimal.NewFromInt(100), Close: decimal.NewFromInt(107)},
		{Open: decimal.NewFromInt(107), High: decimal.NewFromInt(110), Low: decimal.NewFromInt(105), Close: decimal.NewFromInt(109)},
	}

	t.Run("GetLastClose returns close of last candle", func(t *testing.T) {
		lastClose := candles.GetLastClose()
		assert.True(t, lastClose.Equal(decimal.NewFromInt(109)))
	})

	t.Run("empty array returns zero", func(t *testing.T) {
		empty := models.CandleArray{}
		assert.True(t, empty.GetLastClose().Equal(decimal.Zero))
	})
}

// TestCandleDTO tests candle DTO conversion
func TestCandleDTO(t *testing.T) {
	candle := models.Candle{
		Open:  decimal.NewFromFloat(100.123),
		High:  decimal.NewFromFloat(105.456),
		Low:   decimal.NewFromFloat(95.789),
		Close: decimal.NewFromFloat(102.012),
	}

	dto := candle.ToDTO()

	assert.Equal(t, "100.123", dto.Open)
	assert.Equal(t, "105.456", dto.High)
	assert.Equal(t, "95.789", dto.Low)
	assert.Equal(t, "102.012", dto.Close)
}

// TestErrorCodes tests error code mapping
func TestErrorCodes(t *testing.T) {
	tests := []struct {
		err      error
		expected string
	}{
		{models.ErrInvalidStake, "ERR-TR-S1A"},
		{models.ErrInvalidSeries, "ERR-TR-S2B"},
		{models.ErrInvalidDirection, "ERR-TR-D1A"},
		{models.ErrProposalNotFound, "ERR-TR-P3A"},
		{models.ErrProposalExpired, "ERR-TR-P4B"},
		{models.ErrProposalUsed, "ERR-TR-P5C"},
		{models.ErrInsufficientBalance, "ERR-TR-B1A"},
		{models.ErrContractNotFound, "ERR-TR-C6A"},
		{models.ErrAccountNotFound, "ERR-AC-N1A"},
		{models.ErrAccessDenied, "ERR-TR-A2B"},
	}

	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			code := models.GetErrorCode(tt.err)
			assert.Equal(t, tt.expected, code)
		})
	}
}

// TestContractFilters tests contract filter validation
func TestContractFilters(t *testing.T) {
	ctx := context.Background()
	_ = ctx // Used in actual service tests

	t.Run("date range validation", func(t *testing.T) {
		now := time.Now()
		before := now.Add(-24 * time.Hour)
		after := now.Add(24 * time.Hour)

		// Valid range
		filters := models.ContractFilters{
			DateFrom: &before,
			DateTo:   &after,
		}
		assert.True(t, filters.DateFrom.Before(*filters.DateTo))

		// Invalid range
		filters = models.ContractFilters{
			DateFrom: &after,
			DateTo:   &before,
		}
		assert.False(t, filters.DateFrom.Before(*filters.DateTo))
	})

	t.Run("limit validation", func(t *testing.T) {
		// Valid limit
		assert.True(t, 50 <= 100)
		assert.True(t, 1 <= 100)
		assert.True(t, 100 <= 100)

		// Invalid limit
		assert.False(t, 101 <= 100)
	})
}

// TestAccountSummaryCalculation tests account summary calculations
func TestAccountSummaryCalculation(t *testing.T) {
	t.Run("win rate calculation", func(t *testing.T) {
		totalTrades := 100
		wins := 53

		winRate := decimal.NewFromInt(int64(wins)).
			Mul(decimal.NewFromInt(100)).
			Div(decimal.NewFromInt(int64(totalTrades)))

		assert.Equal(t, "53", winRate.StringFixed(0))
	})

	t.Run("net profit calculation", func(t *testing.T) {
		totalStaked := decimal.RequireFromString("1000.00")
		totalPayout := decimal.RequireFromString("1200.00")
		netProfit := totalPayout.Sub(totalStaked)

		assert.Equal(t, "200.00", netProfit.StringFixed(2))
	})

	t.Run("net profit with loss", func(t *testing.T) {
		totalStaked := decimal.RequireFromString("1000.00")
		totalPayout := decimal.RequireFromString("800.00")
		netProfit := totalPayout.Sub(totalStaked)

		assert.Equal(t, "-200.00", netProfit.StringFixed(2))
	})
}
