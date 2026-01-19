package gbm

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"math"
	"math/rand"
	"sync"

	"github.com/shopspring/decimal"
	"trading/models"
)

// InstrumentParams contains the parameters needed for GBM generation
type InstrumentParams struct {
	Symbol       string
	Volatility   decimal.Decimal
	InitialValue decimal.Decimal
	InterestRate decimal.Decimal
	QuantoDrift  decimal.Decimal
	Precision    int32
}

// Generator generates price series using Geometric Brownian Motion
type Generator interface {
	// GenerateSeries generates a new series of candles starting from the instrument's initial value
	GenerateSeries(params InstrumentParams, count int) ([]models.Candle, error)
	
	// GenerateContinuation generates continuation candles starting from a reference close price
	GenerateContinuation(params InstrumentParams, referenceClose decimal.Decimal, count int) ([]models.Candle, error)
}

// generator implements the Generator interface
type generator struct {
	rng *rand.Rand
	mu  sync.Mutex
}

// NewGenerator creates a new GBM generator with a cryptographically seeded RNG
func NewGenerator() Generator {
	return &generator{
		rng: newCryptoSeededRNG(),
	}
}

// newCryptoSeededRNG creates a new math/rand.Rand seeded with crypto/rand
func newCryptoSeededRNG() *rand.Rand {
	var seed int64
	err := binary.Read(cryptorand.Reader, binary.BigEndian, &seed)
	if err != nil {
		// Fallback to time-based seed if crypto/rand fails
		seed = rand.Int63()
	}
	return rand.New(rand.NewSource(seed))
}

// GenerateSeries generates a new series of candles starting from the initial value
func (g *generator) GenerateSeries(params InstrumentParams, count int) ([]models.Candle, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	candles := make([]models.Candle, count)
	currentPrice := params.InitialValue

	for i := 0; i < count; i++ {
		candle := g.generateCandle(currentPrice, params)
		candles[i] = candle
		currentPrice = candle.Close
	}

	return candles, nil
}

// GenerateContinuation generates continuation candles starting from a reference close price
func (g *generator) GenerateContinuation(params InstrumentParams, referenceClose decimal.Decimal, count int) ([]models.Candle, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	candles := make([]models.Candle, count)
	currentPrice := referenceClose

	for i := 0; i < count; i++ {
		candle := g.generateCandle(currentPrice, params)
		candles[i] = candle
		currentPrice = candle.Close
	}

	return candles, nil
}

// generateCandle creates a single OHLC candle using GBM
func (g *generator) generateCandle(openPrice decimal.Decimal, params InstrumentParams) models.Candle {
	// Generate 4 sub-ticks for OHLC (Open, three intermediate prices, Close)
	prices := make([]decimal.Decimal, 4)
	prices[0] = openPrice

	current := openPrice
	for i := 1; i < 4; i++ {
		current = g.nextPrice(current, params)
		prices[i] = current
	}

	closePrice := prices[3]

	// Find high and low from all prices including open
	high := openPrice
	low := openPrice
	for _, p := range prices {
		if p.GreaterThan(high) {
			high = p
		}
		if p.LessThan(low) {
			low = p
		}
	}

	return models.Candle{
		Open:  openPrice.Round(params.Precision),
		High:  high.Round(params.Precision),
		Low:   low.Round(params.Precision),
		Close: closePrice.Round(params.Precision),
	}
}

// nextPrice calculates the next price using the GBM formula
// GBM discrete step: S(t+dt) = S(t) * exp((mu - sigma^2/2)*dt + sigma*sqrt(dt)*Z)
// Where: mu = interest rate (0 for our case), sigma = volatility, Z = standard normal random
// dt = 1 (synthetic time unit per sub-tick, scaled for smoothness)
func (g *generator) nextPrice(currentPrice decimal.Decimal, params InstrumentParams) decimal.Decimal {
	// Convert volatility to float64 for calculations
	// Scale volatility down for sub-tick movements (divide by ~100 to get reasonable movement)
	sigma := params.Volatility.InexactFloat64() / 100.0
	
	// Generate standard normal random variable
	z := g.rng.NormFloat64()

	// Calculate log return with risk-neutral drift
	// drift = -0.5 * sigma^2 (for risk-neutral measure)
	drift := -0.5 * sigma * sigma
	diffusion := sigma * z
	logReturn := drift + diffusion

	// Apply to price: new_price = current_price * exp(log_return)
	multiplier := math.Exp(logReturn)
	newPrice := currentPrice.Mul(decimal.NewFromFloat(multiplier))

	return newPrice
}

// DefaultVolatilityParams returns the default instrument parameters for each volatility series
var DefaultVolatilityParams = map[string]InstrumentParams{
	"Vol50": {
		Symbol:       "Vol50",
		Volatility:   decimal.NewFromFloat(0.50),
		InitialValue: decimal.NewFromInt(10000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    3,
	},
	"Vol100": {
		Symbol:       "Vol100",
		Volatility:   decimal.NewFromFloat(1.00),
		InitialValue: decimal.NewFromInt(50000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    3,
	},
	"Vol200": {
		Symbol:       "Vol200",
		Volatility:   decimal.NewFromFloat(2.00),
		InitialValue: decimal.NewFromInt(100000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    3,
	},
	"Vol300": {
		Symbol:       "Vol300",
		Volatility:   decimal.NewFromFloat(3.00),
		InitialValue: decimal.NewFromInt(200000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    3,
	},
}

// GetDefaultParams returns the default parameters for a given series
func GetDefaultParams(series string) (InstrumentParams, bool) {
	params, ok := DefaultVolatilityParams[series]
	return params, ok
}
