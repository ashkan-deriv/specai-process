// Package tests provides unit tests for the market service.
package tests

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/swipegame/market/models"
	"github.com/swipegame/market/service"
)

// MockInstrumentRepository is a mock implementation of InstrumentRepository.
type MockInstrumentRepository struct {
	mock.Mock
}

func (m *MockInstrumentRepository) FindAll(ctx context.Context) ([]models.Instrument, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Instrument), args.Error(1)
}

func (m *MockInstrumentRepository) FindAllActive(ctx context.Context) ([]models.Instrument, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Instrument), args.Error(1)
}

func (m *MockInstrumentRepository) FindBySymbol(ctx context.Context, symbol string) (*models.Instrument, error) {
	args := m.Called(ctx, symbol)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Instrument), args.Error(1)
}

func (m *MockInstrumentRepository) Exists(ctx context.Context, symbol string) (bool, error) {
	args := m.Called(ctx, symbol)
	return args.Bool(0), args.Error(1)
}

func (m *MockInstrumentRepository) UpsertMany(ctx context.Context, instruments []models.Instrument) error {
	args := m.Called(ctx, instruments)
	return args.Error(0)
}

// Test fixtures
var (
	testInstrumentVol50 = models.Instrument{
		Symbol:       "Vol50",
		Name:         "Volatility 50 Index",
		Description:  "Low volatility synthetic index",
		Volatility:   decimal.NewFromFloat(0.50),
		InitialValue: decimal.NewFromInt(10000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    decimal.NewFromFloat(0.001),
		IsActive:     true,
		IsDefault:    false,
	}

	testInstrumentVol100 = models.Instrument{
		Symbol:       "Vol100",
		Name:         "Volatility 100 Index",
		Description:  "Standard volatility synthetic index",
		Volatility:   decimal.NewFromFloat(1.00),
		InitialValue: decimal.NewFromInt(50000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    decimal.NewFromFloat(0.001),
		IsActive:     true,
		IsDefault:    true,
	}

	testInstrumentInactive = models.Instrument{
		Symbol:       "VolInactive",
		Name:         "Inactive Index",
		Description:  "Inactive instrument for testing",
		Volatility:   decimal.NewFromFloat(0.50),
		InitialValue: decimal.NewFromInt(10000),
		InterestRate: decimal.Zero,
		QuantoDrift:  decimal.Zero,
		Precision:    decimal.NewFromFloat(0.001),
		IsActive:     false,
		IsDefault:    false,
	}
)

// TC-MK-L1A: Test listing all instruments
func TestListInstruments_All(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)
	ctx := context.Background()

	allInstruments := []models.Instrument{testInstrumentVol50, testInstrumentVol100}
	mockRepo.On("FindAll", ctx).Return(allInstruments, nil)

	result, err := svc.ListInstruments(ctx, false)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Vol50", result[0].Symbol)
	assert.Equal(t, "Vol100", result[1].Symbol)
	mockRepo.AssertExpectations(t)
}

// TC-MK-L2B: Test listing with active_only=true
func TestListInstruments_ActiveOnly(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)
	ctx := context.Background()

	activeInstruments := []models.Instrument{testInstrumentVol50, testInstrumentVol100}
	mockRepo.On("FindAllActive", ctx).Return(activeInstruments, nil)

	result, err := svc.ListInstruments(ctx, true)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	for _, inst := range result {
		assert.True(t, inst.IsActive)
	}
	mockRepo.AssertExpectations(t)
}

// TC-MK-G3C: Test getting a valid instrument
func TestGetInstrument_Valid(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)
	ctx := context.Background()

	mockRepo.On("FindBySymbol", ctx, "Vol100").Return(&testInstrumentVol100, nil)

	result, err := svc.GetInstrument(ctx, "Vol100")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Vol100", result.Symbol)
	assert.Equal(t, "Volatility 100 Index", result.Name)
	assert.True(t, result.IsDefault)
	mockRepo.AssertExpectations(t)
}

// TC-MK-G4D: Test getting an invalid instrument (not found)
func TestGetInstrument_NotFound(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)
	ctx := context.Background()

	mockRepo.On("FindBySymbol", ctx, "InvalidSymbol").Return(nil, models.ErrInstrumentNotFound)

	result, err := svc.GetInstrument(ctx, "InvalidSymbol")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, models.ErrInstrumentNotFound, err)
	mockRepo.AssertExpectations(t)
}

// TC-MK-S5E: Test GetInstrumentParams with valid symbol
func TestGetInstrumentParams_Valid(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	mockRepo.On("FindBySymbol", mock.Anything, "Vol100").Return(&testInstrumentVol100, nil)

	params, err := svc.GetInstrumentParams("Vol100")

	assert.NoError(t, err)
	assert.NotNil(t, params)
	assert.Equal(t, "Vol100", params.Symbol)
	assert.True(t, params.Volatility.Equal(decimal.NewFromFloat(1.00)))
	assert.True(t, params.InitialValue.Equal(decimal.NewFromInt(50000)))
	mockRepo.AssertExpectations(t)
}

// TC-MK-S6F: Test GetInstrumentParams with invalid symbol
func TestGetInstrumentParams_Invalid(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	mockRepo.On("FindBySymbol", mock.Anything, "InvalidSymbol").Return(nil, models.ErrInstrumentNotFound)

	params, err := svc.GetInstrumentParams("InvalidSymbol")

	assert.Error(t, err)
	assert.Nil(t, params)
	assert.Equal(t, models.ErrInstrumentNotFound, err)
	mockRepo.AssertExpectations(t)
}

// TC-MK-A7G: Test IsInstrumentActive with valid active instrument
func TestIsInstrumentActive_Active(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	mockRepo.On("FindBySymbol", mock.Anything, "Vol100").Return(&testInstrumentVol100, nil)

	isActive, err := svc.IsInstrumentActive("Vol100")

	assert.NoError(t, err)
	assert.True(t, isActive)
	mockRepo.AssertExpectations(t)
}

// TC-MK-A8H: Test IsInstrumentActive with valid inactive instrument
func TestIsInstrumentActive_Inactive(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	mockRepo.On("FindBySymbol", mock.Anything, "VolInactive").Return(&testInstrumentInactive, nil)

	isActive, err := svc.IsInstrumentActive("VolInactive")

	assert.NoError(t, err)
	assert.False(t, isActive)
	mockRepo.AssertExpectations(t)
}

// TC-MK-A9I: Test IsInstrumentActive with invalid symbol
func TestIsInstrumentActive_Invalid(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	mockRepo.On("FindBySymbol", mock.Anything, "InvalidSymbol").Return(nil, models.ErrInstrumentNotFound)

	isActive, err := svc.IsInstrumentActive("InvalidSymbol")

	assert.Error(t, err)
	assert.False(t, isActive)
	assert.Equal(t, models.ErrInstrumentNotFound, err)
	mockRepo.AssertExpectations(t)
}

// Test ListActiveInstruments
func TestListActiveInstruments(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	activeInstruments := []models.Instrument{testInstrumentVol50, testInstrumentVol100}
	mockRepo.On("FindAllActive", mock.Anything).Return(activeInstruments, nil)

	symbols, err := svc.ListActiveInstruments()

	assert.NoError(t, err)
	assert.Len(t, symbols, 2)
	assert.Contains(t, symbols, "Vol50")
	assert.Contains(t, symbols, "Vol100")
	mockRepo.AssertExpectations(t)
}

// Test empty symbol validation
func TestGetInstrument_EmptySymbol(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)
	ctx := context.Background()

	result, err := svc.GetInstrument(ctx, "")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, models.ErrInvalidSymbol, err)
}

func TestGetInstrumentParams_EmptySymbol(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	params, err := svc.GetInstrumentParams("")

	assert.Error(t, err)
	assert.Nil(t, params)
	assert.Equal(t, models.ErrInvalidSymbol, err)
}

func TestIsInstrumentActive_EmptySymbol(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)

	isActive, err := svc.IsInstrumentActive("")

	assert.Error(t, err)
	assert.False(t, isActive)
	assert.Equal(t, models.ErrInvalidSymbol, err)
}

// TC-MK-D3M: Test SeedInstruments
func TestSeedInstruments(t *testing.T) {
	mockRepo := new(MockInstrumentRepository)
	svc := service.NewInstrumentService(mockRepo)
	ctx := context.Background()

	instruments := []models.Instrument{testInstrumentVol50, testInstrumentVol100}
	mockRepo.On("UpsertMany", ctx, instruments).Return(nil)

	err := svc.SeedInstruments(ctx, instruments)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// Test Instrument.ToParams conversion
func TestInstrumentToParams(t *testing.T) {
	instrument := testInstrumentVol100

	params := instrument.ToParams()

	assert.Equal(t, "Vol100", params.Symbol)
	assert.True(t, params.Volatility.Equal(decimal.NewFromFloat(1.00)))
	assert.True(t, params.InitialValue.Equal(decimal.NewFromInt(50000)))
	assert.True(t, params.InterestRate.Equal(decimal.Zero))
	assert.True(t, params.QuantoDrift.Equal(decimal.Zero))
	assert.True(t, params.Precision.Equal(decimal.NewFromFloat(0.001)))
}
