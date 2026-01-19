// Package tests contains unit and integration tests for the accounts service.
package tests

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/swipegame/accounts/models"
	"github.com/swipegame/accounts/service"
)

// MockRepository is a mock implementation of AccountRepository.
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Create(ctx context.Context, account *models.Account) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockRepository) GetByID(ctx context.Context, accountID string) (*models.Account, error) {
	args := m.Called(ctx, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Account), args.Error(1)
}

func (m *MockRepository) UpdateBalance(ctx context.Context, accountID string, newBalance decimal.Decimal) error {
	args := m.Called(ctx, accountID, newBalance)
	return args.Error(0)
}

func (m *MockRepository) GetNextID(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRepository) CreateTransaction(ctx context.Context, tx *models.Transaction) error {
	args := m.Called(ctx, tx)
	return args.Error(0)
}

func (m *MockRepository) GetTransactionByReference(ctx context.Context, accountID, referenceID string) (*models.Transaction, error) {
	args := m.Called(ctx, accountID, referenceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Transaction), args.Error(1)
}

func (m *MockRepository) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// For testing, just execute the function directly
	return fn(ctx)
}

// TC-AC-A1B: Create account with valid currency
func TestCreateAccount_ValidCurrency(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	mockRepo.On("GetNextID", mock.Anything).Return(int64(1001), nil)
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Account")).Return(nil)

	account, err := svc.CreateAccount(context.Background(), "USD", nil)

	assert.NoError(t, err)
	assert.NotNil(t, account)
	assert.Equal(t, "SW1001", account.ID)
	assert.Equal(t, "USD", account.Currency)
	assert.True(t, account.Balance.Equal(decimal.Zero))
	mockRepo.AssertExpectations(t)
}

// TC-AC-C2D: Create account with invalid currency
func TestCreateAccount_InvalidCurrency(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	testCases := []struct {
		name     string
		currency string
	}{
		{"too short", "US"},
		{"too long", "USDD"},
		{"invalid code", "XXX"},
		{"lowercase", "usd"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			account, err := svc.CreateAccount(context.Background(), tc.currency, nil)

			assert.Error(t, err)
			assert.Nil(t, account)
			assert.ErrorIs(t, err, models.ErrInvalidCurrency)
		})
	}
}

// TC-AC-E3F: Get existing account
func TestGetAccount_Existing(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	expectedAccount := &models.Account{
		ID:       "SW1001",
		Currency: "USD",
		Balance:  decimal.NewFromFloat(100.50),
	}
	mockRepo.On("GetByID", mock.Anything, "SW1001").Return(expectedAccount, nil)

	account, err := svc.GetAccount(context.Background(), "SW1001")

	assert.NoError(t, err)
	assert.NotNil(t, account)
	assert.Equal(t, "SW1001", account.ID)
	assert.Equal(t, "100.5", account.Balance.String())
	mockRepo.AssertExpectations(t)
}

// TC-AC-G4H: Get non-existent account
func TestGetAccount_NotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	mockRepo.On("GetByID", mock.Anything, "SW9999").Return(nil, models.ErrAccountNotFound)

	account, err := svc.GetAccount(context.Background(), "SW9999")

	assert.Error(t, err)
	assert.Nil(t, account)
	assert.ErrorIs(t, err, models.ErrAccountNotFound)
	mockRepo.AssertExpectations(t)
}

// TC-AC-I5J: Deposit with valid amount
func TestDeposit_ValidAmount(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	existingAccount := &models.Account{
		ID:       "SW1001",
		Currency: "USD",
		Balance:  decimal.NewFromFloat(100.00),
	}

	mockRepo.On("GetTransactionByReference", mock.Anything, "SW1001", "550e8400-e29b-41d4-a716-446655440000").Return(nil, nil)
	mockRepo.On("GetByID", mock.Anything, "SW1001").Return(existingAccount, nil)
	mockRepo.On("UpdateBalance", mock.Anything, "SW1001", decimal.NewFromFloat(150.00)).Return(nil)
	mockRepo.On("CreateTransaction", mock.Anything, mock.AnythingOfType("*models.Transaction")).Return(nil)

	tx, err := svc.Deposit(context.Background(), "SW1001", decimal.NewFromFloat(50.00), "550e8400-e29b-41d4-a716-446655440000")

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, models.TxTypeDeposit, tx.Type)
	assert.True(t, tx.Amount.Equal(decimal.NewFromFloat(50.00)))
	mockRepo.AssertExpectations(t)
}

// TC-AC-K6L: Deposit idempotency - same key returns same result
func TestDeposit_Idempotency(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	existingTx := &models.Transaction{
		ID:           "TXN-AC-ABC123",
		AccountID:    "SW1001",
		Type:         models.TxTypeDeposit,
		Amount:       decimal.NewFromFloat(50.00),
		BalanceAfter: decimal.NewFromFloat(150.00),
		ReferenceID:  "550e8400-e29b-41d4-a716-446655440000",
	}

	mockRepo.On("GetTransactionByReference", mock.Anything, "SW1001", "550e8400-e29b-41d4-a716-446655440000").Return(existingTx, nil)

	tx, err := svc.Deposit(context.Background(), "SW1001", decimal.NewFromFloat(50.00), "550e8400-e29b-41d4-a716-446655440000")

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, existingTx.ID, tx.ID)
	mockRepo.AssertExpectations(t)
}

// TC-AC-M7N: Withdraw with sufficient balance
func TestWithdraw_SufficientBalance(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	existingAccount := &models.Account{
		ID:       "SW1001",
		Currency: "USD",
		Balance:  decimal.NewFromFloat(100.00),
	}

	mockRepo.On("GetTransactionByReference", mock.Anything, "SW1001", "660e8400-e29b-41d4-a716-446655440001").Return(nil, nil)
	mockRepo.On("GetByID", mock.Anything, "SW1001").Return(existingAccount, nil)
	mockRepo.On("UpdateBalance", mock.Anything, "SW1001", decimal.NewFromFloat(50.00)).Return(nil)
	mockRepo.On("CreateTransaction", mock.Anything, mock.AnythingOfType("*models.Transaction")).Return(nil)

	tx, err := svc.Withdraw(context.Background(), "SW1001", decimal.NewFromFloat(50.00), "660e8400-e29b-41d4-a716-446655440001")

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, models.TxTypeWithdraw, tx.Type)
	mockRepo.AssertExpectations(t)
}

// TC-AC-O8P: Withdraw with insufficient balance
func TestWithdraw_InsufficientBalance(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	existingAccount := &models.Account{
		ID:       "SW1001",
		Currency: "USD",
		Balance:  decimal.NewFromFloat(30.00),
	}

	mockRepo.On("GetTransactionByReference", mock.Anything, "SW1001", "660e8400-e29b-41d4-a716-446655440001").Return(nil, nil)
	mockRepo.On("GetByID", mock.Anything, "SW1001").Return(existingAccount, nil)

	tx, err := svc.Withdraw(context.Background(), "SW1001", decimal.NewFromFloat(50.00), "660e8400-e29b-41d4-a716-446655440001")

	assert.Error(t, err)
	assert.Nil(t, tx)
	assert.ErrorIs(t, err, models.ErrInsufficientBalance)
	mockRepo.AssertExpectations(t)
}

// TC-AC-S1T: DebitAccount internal API
func TestDebitAccount(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	existingAccount := &models.Account{
		ID:       "SW1001",
		Currency: "USD",
		Balance:  decimal.NewFromFloat(100.00),
	}

	mockRepo.On("GetTransactionByReference", mock.Anything, "SW1001", "contract-123").Return(nil, nil)
	mockRepo.On("GetByID", mock.Anything, "SW1001").Return(existingAccount, nil)
	mockRepo.On("UpdateBalance", mock.Anything, "SW1001", decimal.NewFromFloat(90.00)).Return(nil)
	mockRepo.On("CreateTransaction", mock.Anything, mock.AnythingOfType("*models.Transaction")).Return(nil)

	tx, err := svc.DebitAccount(context.Background(), "SW1001", decimal.NewFromFloat(10.00), "contract-123")

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, models.TxTypeStake, tx.Type)
	mockRepo.AssertExpectations(t)
}

// TC-AC-U2V: CreditAccount internal API
func TestCreditAccount(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	existingAccount := &models.Account{
		ID:       "SW1001",
		Currency: "USD",
		Balance:  decimal.NewFromFloat(90.00),
	}

	mockRepo.On("GetTransactionByReference", mock.Anything, "SW1001", "contract-123-payout").Return(nil, nil)
	mockRepo.On("GetByID", mock.Anything, "SW1001").Return(existingAccount, nil)
	mockRepo.On("UpdateBalance", mock.Anything, "SW1001", decimal.NewFromFloat(108.87)).Return(nil)
	mockRepo.On("CreateTransaction", mock.Anything, mock.AnythingOfType("*models.Transaction")).Return(nil)

	tx, err := svc.CreditAccount(context.Background(), "SW1001", decimal.NewFromFloat(18.87), "contract-123-payout")

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, models.TxTypePayout, tx.Type)
	mockRepo.AssertExpectations(t)
}

// TC-AC-W3X: RecordZeroPayout internal API
func TestRecordZeroPayout(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	existingAccount := &models.Account{
		ID:       "SW1001",
		Currency: "USD",
		Balance:  decimal.NewFromFloat(90.00),
	}

	mockRepo.On("GetTransactionByReference", mock.Anything, "SW1001", "contract-456-loss").Return(nil, nil)
	mockRepo.On("GetByID", mock.Anything, "SW1001").Return(existingAccount, nil)
	mockRepo.On("CreateTransaction", mock.Anything, mock.AnythingOfType("*models.Transaction")).Return(nil)

	tx, err := svc.RecordZeroPayout(context.Background(), "SW1001", "contract-456-loss")

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, models.TxTypeZero, tx.Type)
	assert.True(t, tx.Amount.Equal(decimal.Zero))
	mockRepo.AssertExpectations(t)
}

// Test amount validation
func TestValidateAmount(t *testing.T) {
	mockRepo := new(MockRepository)
	logger := zerolog.Nop()
	svc := service.New(mockRepo, logger)

	testCases := []struct {
		name      string
		amount    string
		expectErr bool
	}{
		{"valid amount", "100.00", false},
		{"valid small amount", "1.00", false},
		{"zero amount", "0.00", true},
		{"negative amount", "-10.00", true},
		{"too many decimals", "10.001", true},
		{"too large", "1000001.00", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			amount, _ := decimal.NewFromString(tc.amount)
			_, err := svc.Deposit(context.Background(), "SW1001", amount, "550e8400-e29b-41d4-a716-446655440000")

			if tc.expectErr {
				assert.Error(t, err)
			}
		})
	}
}
