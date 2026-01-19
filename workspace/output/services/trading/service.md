# Trading Service Specification

**Service ID**: SVC-TR-L8K  
**Service Name**: `trading`  
**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

## 1. OVERVIEW

The Trading service manages the complete trade lifecycle for the Swipe Game platform—from proposal generation through execution to portfolio management. It owns the GBM (Geometric Brownian Motion) price series generation algorithm and handles all trading business logic including win/loss evaluation and payout calculation.

**Domain Alignment**: Trading Domain (DOM-TR-L8K)  
**Bounded Context**: Trade proposals, contract execution, portfolio management, price series generation

**Entities Owned**:
- Proposal (ENT-TR-L8K): Transient trade offers with 20-candle snapshots
- Contract (ENT-TR-M9J): Executed trades with complete 40-candle series

---

## 2. TECH STACK

| Technology | Choice | Rationale |
|------------|--------|-----------|
| **Language** | Go 1.21+ | Workspace preference; excellent concurrency for GBM calculations, strong typing |
| **Web Framework** | Gin | Workspace preference; lightweight, fast, middleware support for request validation |
| **Database** | PostgreSQL 15+ | Workspace preference; JSONB for candle storage, SERIALIZABLE isolation for trade atomicity |
| **ORM/Query** | sqlx | Lightweight SQL toolkit, full control over queries, JSONB handling |
| **Decimal** | shopspring/decimal | Precise decimal arithmetic for prices and payouts |
| **UUID Generation** | google/uuid | Proposal and contract ID generation |
| **Random** | crypto/rand + math/rand | Cryptographically seeded RNG for GBM |
| **Validation** | go-playground/validator | Request validation with struct tags |
| **Logging** | zerolog | High-performance structured logging |
| **Configuration** | envconfig | Environment-based configuration |
| **Testing** | testify + sqlmock | Standard Go testing with assertions and database mocking |

---

## 3. USER STORY COVERAGE

| Story ID | Summary | Component |
|----------|---------|-----------|
| US-TR-T3C | View 20-candle chart snapshot | Service/GBM |
| US-TR-T4D | See potential payout before trade | Handlers/Service |
| US-TR-T5E | 5-minute proposal validity | Service (TTL logic) |
| US-TR-T6F | New proposal on settings change | Handlers/Service |
| US-TR-T7G | Swipe UP for rise prediction | Handlers/Service |
| US-TR-T8H | Swipe DOWN for fall prediction | Handlers/Service |
| US-TR-T9I | Instant trade execution | Service (atomic transaction) |
| US-TR-T10J | Watch continuation candles animate | Service (returns candles) |
| US-TR-T11K | Entry/exit markers on chart | Repository (stores ref/exit) |
| US-TR-T12L | WIN/LOSS result | Service (evaluation logic) |
| US-TR-T13M | Profit amount on WIN | Service (payout calculation) |
| US-TR-T15O | Loss amount on LOSS | Service (zero payout) |
| US-TR-T16P | Swipe LEFT for new round | Handlers (new proposal) |
| US-TR-T17Q | Auto-load fresh proposal | Handlers/Service |
| US-TR-T18R | View trade history | Handlers/Repository |
| US-TR-T19S | Filter by date range | Repository (query filters) |
| US-TR-T20T | Filter by market/series | Repository (query filters) |
| US-TR-T21U | Filter by result | Repository (query filters) |
| US-TR-T22V | All-time account statistics | Service/Repository |
| US-TR-T23W | View full 40-candle series | Repository |
| US-TR-T45S | Notify on proposal expiry | Handlers (error response) |
| US-TR-T46T | Notify on insufficient balance | Handlers (error response) |
| US-TR-T47U | Notify on invalid stake | Handlers (error response) |
| US-XU-A1C | Admin access to contract history | Repository |
| US-XU-A2D | Complete 40-candle series stored | Repository (JSONB storage) |

---

## 4. ARCHITECTURE DESIGN

### 4.1 Design Rationale

The Trading service follows a **standard layered architecture** with an additional GBM component for price generation, appropriate for a Score 5 PRD complexity:

```
┌─────────────────────────────────────────────────────────────────┐
│                      HTTP Layer (Gin)                            │
│  ┌─────────────────────────────────────────────────────────┐     │
│  │                   Handlers Layer                         │     │
│  │  - Request parsing & validation                          │     │
│  │  - Response formatting                                   │     │
│  │  - Error mapping to HTTP codes                           │     │
│  └─────────────────────────────────────────────────────────┘     │
│                           │                                       │
│  ┌─────────────────────────────────────────────────────────┐     │
│  │                   Service Layer                          │     │
│  │  - Trade lifecycle management                            │     │
│  │  - Proposal creation & validation                        │     │
│  │  - Trade execution & result evaluation                   │     │
│  │  - Portfolio queries & statistics                        │     │
│  └─────────────────────────────────────────────────────────┘     │
│                           │                                       │
│  ┌─────────────────────────────────────────────────────────┐     │
│  │                    GBM Module                            │     │
│  │  - Price series generation algorithm                     │     │
│  │  - Candle construction                                   │     │
│  │  - Volatility parameter handling                         │     │
│  └─────────────────────────────────────────────────────────┘     │
│                           │                                       │
│  ┌─────────────────────────────────────────────────────────┐     │
│  │                  Repository Layer                        │     │
│  │  - Proposal CRUD operations                              │     │
│  │  - Contract storage & queries                            │     │
│  │  - SERIALIZABLE transaction management                   │     │
│  └─────────────────────────────────────────────────────────┘     │
│                           │                                       │
│  ┌─────────────────────────────────────────────────────────┐     │
│  │                    PostgreSQL                            │     │
│  │  - proposals table (transient)                           │     │
│  │  - contracts table (permanent)                           │     │
│  └─────────────────────────────────────────────────────────┘     │
│                           │                                       │
│  ┌─────────────────────────────────────────────────────────┐     │
│  │            External Module Dependencies                  │     │
│  │  - accounts module (balance ops)                         │     │
│  │  - market module (instrument params)                     │     │
│  └─────────────────────────────────────────────────────────┘     │
└─────────────────────────────────────────────────────────────────┘
```

**Why This Structure**:
1. **Separation of Concerns**: Clear boundaries between HTTP handling, business logic, GBM algorithm, and persistence
2. **GBM Isolation**: Price generation algorithm is encapsulated for testing and potential future enhancements
3. **Testability**: Each layer can be unit tested with mocked dependencies
4. **Atomic Operations**: Repository layer manages SERIALIZABLE transactions for trade execution
5. **Module Integration**: Clean interfaces for consuming accounts and market modules

### 4.2 Data Flow

**Proposal Creation Flow**:
```
Client Request
     │
     ▼
Handler (validate request)
     │
     ▼
Service.CreateProposal()
     │
     ├──► accounts.GetBalance() → Validate sufficient funds
     │
     ├──► market.GetInstrumentParams() → Get volatility for GBM
     │
     ├──► GBM.GenerateSeries(20 candles) → Create price snapshot
     │
     ├──► Repository.DeleteExistingProposal() → One active per account
     │
     └──► Repository.CreateProposal() → Store proposal
     │
     ▼
Handler (format response with candles, payout)
```

**Trade Execution Flow**:
```
Client Request (proposal_id, direction)
     │
     ▼
Handler (validate request)
     │
     ▼
Service.ExecuteTrade() [SERIALIZABLE transaction]
     │
     ├──► Repository.GetProposal() → Validate exists, not expired, not used
     │
     ├──► accounts.DebitAccount(stake) → Deduct stake
     │
     ├──► GBM.GenerateContinuation(20 candles) → Continue from reference
     │
     ├──► EvaluateResult() → Compare exit vs reference, apply direction
     │
     ├──► IF WIN: accounts.CreditAccount(payout)
     │    IF LOSS: accounts.RecordZeroPayout()
     │
     ├──► Repository.CreateContract() → Store 40 candles + result
     │
     └──► Repository.DeleteProposal() → Proposal consumed
     │
     ▼
Handler (format response with contract, balance)
```

### 4.3 Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| **JSONB for candles** | Efficient storage of 40 OHLC candles as array, native PostgreSQL support |
| **UUID proposal/contract IDs** | Unpredictable, globally unique identifiers for security |
| **5-minute fixed TTL** | Simple expiration logic, per PRD specification |
| **One proposal per account** | Prevents gaming, simplifies UI state management |
| **SERIALIZABLE isolation** | Guarantees atomic trade execution, prevents race conditions |
| **Crypto-seeded RNG** | Unpredictable GBM series for fair trading |
| **Tie = Loss rule** | Per PRD, strictly greater/less required for win |

---

## 5. DIRECTORY STRUCTURE

```
internal/trading/
├── handlers/
│   ├── handlers.go              # Handler struct and constructor
│   ├── proposal_handler.go      # Create proposal endpoint
│   ├── execute_handler.go       # Execute trade endpoint
│   ├── contract_handler.go      # List/Get contract endpoints
│   ├── summary_handler.go       # Account summary endpoint
│   └── dto.go                   # Request/Response DTOs
├── service/
│   ├── service.go               # Service interface and constructor
│   ├── proposal_service.go      # Proposal creation logic
│   ├── execute_service.go       # Trade execution logic
│   ├── evaluation_service.go    # Win/loss evaluation logic
│   ├── portfolio_service.go     # Portfolio queries and stats
│   └── payout_calculator.go     # Payout formula implementation
├── gbm/
│   ├── generator.go             # GBM algorithm implementation
│   ├── candle.go                # Candle construction
│   └── rng.go                   # Cryptographically seeded RNG
├── repository/
│   ├── repository.go            # Repository interface
│   ├── proposal_repository.go   # Proposal CRUD
│   ├── contract_repository.go   # Contract CRUD and queries
│   └── queries.go               # SQL query constants
├── models/
│   ├── proposal.go              # Proposal domain model
│   ├── contract.go              # Contract domain model
│   ├── candle.go                # Candle value object
│   ├── direction.go             # Direction enum (up/down)
│   ├── result.go                # Result enum (won/lost)
│   └── errors.go                # Domain-specific errors
├── config/
│   └── config.go                # Configuration struct
├── migrations/
│   ├── 001_create_proposals.up.sql
│   ├── 001_create_proposals.down.sql
│   ├── 002_create_contracts.up.sql
│   └── 002_create_contracts.down.sql
└── tests/
    ├── handler_test.go          # Handler unit tests
    ├── service_test.go          # Service unit tests
    ├── gbm_test.go              # GBM algorithm tests
    ├── repository_test.go       # Repository unit tests
    └── integration_test.go      # Integration tests
```

---

## 6. MODULE/COMPONENT SPECIFICATIONS

### 6.1 Handlers Layer

**Purpose**: HTTP request handling, validation, and response formatting

**Files**: `handlers/handlers.go`, `handlers/proposal_handler.go`, `handlers/execute_handler.go`, `handlers/contract_handler.go`, `handlers/summary_handler.go`, `handlers/dto.go`

**Core Functionality**:

| Handler | Endpoint | Method | Description |
|---------|----------|--------|-------------|
| `CreateProposal` | `/v1/accounts/{account_id}/proposals` | POST | Creates new proposal with 20-candle snapshot |
| `ExecuteTrade` | `/v1/proposals/{proposal_id}/execute` | POST | Executes trade with direction |
| `ListContracts` | `/v1/accounts/{account_id}/contracts` | GET | Lists contracts with filters and pagination |
| `GetSummary` | `/v1/accounts/{account_id}/summary` | GET | Returns all-time trading statistics |
| `GetContract` | `/v1/contracts/{contract_id}` | GET | Returns single contract with full series |
| `Health` | `/health` | GET | Service health status |

**Request DTOs**:
```go
type CreateProposalRequest struct {
    Stake  string `json:"stake" validate:"required,decimal,min=1,max=1000"`
    Series string `json:"series" validate:"required,oneof=Vol50 Vol100 Vol200 Vol300"`
}

type ExecuteTradeRequest struct {
    Direction string `json:"direction" validate:"required,oneof=up down"`
}

type ListContractsQuery struct {
    DateFrom string `form:"date_from" validate:"omitempty,datetime=2006-01-02"`
    DateTo   string `form:"date_to" validate:"omitempty,datetime=2006-01-02"`
    Series   string `form:"series" validate:"omitempty,oneof=Vol50 Vol100 Vol200 Vol300"`
    Result   string `form:"result" validate:"omitempty,oneof=won lost"`
    Limit    int    `form:"limit" validate:"omitempty,min=1,max=100"`
    Offset   int    `form:"offset" validate:"omitempty,min=0"`
}

type GetContractQuery struct {
    AccountID string `form:"account_id" validate:"required"`
}
```

**Response DTOs**:
```go
type ProposalResponse struct {
    ProposalID     string         `json:"proposal_id"`
    AccountID      string         `json:"account_id"`
    Stake          string         `json:"stake"`
    Series         string         `json:"series"`
    Payout         string         `json:"payout"`
    ExpiresAt      string         `json:"expires_at"`
    Candles        []CandleDTO    `json:"candles"`
    ReferenceClose string         `json:"reference_close"`
    CreatedAt      string         `json:"created_at"`
}

type TradeResultResponse struct {
    ContractID           string      `json:"contract_id"`
    AccountID            string      `json:"account_id"`
    ProposalID           string      `json:"proposal_id"`
    Stake                string      `json:"stake"`
    Series               string      `json:"series"`
    Direction            string      `json:"direction"`
    Result               string      `json:"result"`
    Payout               string      `json:"payout"`
    Profit               string      `json:"profit"`
    ReferenceClose       string      `json:"reference_close"`
    ExitClose            string      `json:"exit_close"`
    ContinuationCandles  []CandleDTO `json:"continuation_candles"`
    BalanceAfter         string      `json:"balance_after"`
    ExecutedAt           string      `json:"executed_at"`
}

type ContractSummaryResponse struct {
    ContractID string `json:"contract_id"`
    Stake      string `json:"stake"`
    Series     string `json:"series"`
    Direction  string `json:"direction"`
    Result     string `json:"result"`
    Payout     string `json:"payout"`
    Profit     string `json:"profit"`
    ExecutedAt string `json:"executed_at"`
}

type ContractListResponse struct {
    Contracts  []ContractSummaryResponse `json:"contracts"`
    Pagination PaginationDTO             `json:"pagination"`
}

type ContractDetailResponse struct {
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

type AccountSummaryResponse struct {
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

type CandleDTO struct {
    Open  string `json:"open"`
    High  string `json:"high"`
    Low   string `json:"low"`
    Close string `json:"close"`
}

type PaginationDTO struct {
    Total   int  `json:"total"`
    Limit   int  `json:"limit"`
    Offset  int  `json:"offset"`
    HasMore bool `json:"has_more"`
}
```

**Error Mapping**:

| Domain Error | HTTP Status | Error Code |
|--------------|-------------|------------|
| `ErrInvalidStake` | 400 | ERR-TR-S1A |
| `ErrInvalidSeries` | 400 | ERR-TR-S2B |
| `ErrInvalidDirection` | 400 | ERR-TR-D1A |
| `ErrInvalidProposal` | 400 | ERR-TR-P3A |
| `ErrProposalExpired` | 410 | ERR-TR-P4B |
| `ErrProposalUsed` | 409 | ERR-TR-P5C |
| `ErrInsufficientBalance` | 402 | ERR-TR-B1A |
| `ErrInvalidDateRange` | 400 | ERR-TR-F1A |
| `ErrLimitExceeded` | 400 | ERR-TR-F2B |
| `ErrInvalidSeriesFilter` | 400 | ERR-TR-F3C |
| `ErrInvalidResultFilter` | 400 | ERR-TR-F4D |
| `ErrMissingAccountID` | 400 | ERR-TR-A1A |
| `ErrAccessDenied` | 403 | ERR-TR-A2B |
| `ErrContractNotFound` | 404 | ERR-TR-C6A |
| `ErrAccountNotFound` | 404 | ERR-AC-N1A |
| Internal errors | 500 | ERR-TR-X9Z |

### 6.2 Service Layer

**Purpose**: Business logic for trade lifecycle, proposal management, and portfolio operations

**Files**: `service/service.go`, `service/proposal_service.go`, `service/execute_service.go`, `service/evaluation_service.go`, `service/portfolio_service.go`, `service/payout_calculator.go`

**Service Interface**:
```go
type TradingService interface {
    // Proposal operations
    CreateProposal(ctx context.Context, accountID string, stake decimal.Decimal, series string) (*models.Proposal, error)
    GetProposal(ctx context.Context, proposalID string) (*models.Proposal, error)
    
    // Trade execution
    ExecuteTrade(ctx context.Context, proposalID string, direction models.Direction) (*models.TradeResult, error)
    
    // Portfolio operations
    ListContracts(ctx context.Context, accountID string, filters ContractFilters) (*models.ContractList, error)
    GetContract(ctx context.Context, contractID string, accountID string) (*models.Contract, error)
    GetAccountSummary(ctx context.Context, accountID string) (*models.AccountSummary, error)
}
```

**Business Rules**:

| Rule ID | Description | Implementation |
|---------|-------------|----------------|
| BR-TR-Q9R | Proposal expires after 5 minutes | `expires_at = created_at + 5min` |
| BR-TR-S0T | New proposal invalidates previous | Delete existing before create |
| BR-TR-U1V | One active proposal per account | Unique constraint + delete-insert |
| BR-TR-A4B | Minimum stake $1.00 | Validation in handler/service |
| BR-TR-C5D | Maximum stake $1,000.00 | Validation in handler/service |
| BR-TR-E6F | Stake precision 2 decimals | Decimal parsing validation |
| BR-TR-K6L | Payout = stake / 0.53 | PayoutCalculator implementation |
| BR-TR-A1B | UP wins if exit > reference | EvaluateResult logic |
| BR-TR-E3F | DOWN wins if exit < reference | EvaluateResult logic |
| BR-TR-I5J | Tie (equal) = loss | EvaluateResult strict comparison |

**Payout Calculator**:
```go
const PayoutDivisor = "0.53"  // 50% win chance + 3% commission

func CalculatePayout(stake decimal.Decimal) decimal.Decimal {
    divisor := decimal.RequireFromString(PayoutDivisor)
    return stake.Div(divisor).Round(2)  // Result: ~1.887x stake
}

func CalculateProfit(stake, payout decimal.Decimal, won bool) decimal.Decimal {
    if won {
        return payout.Sub(stake)  // Net profit
    }
    return stake.Neg()  // Loss is negative stake
}
```

**Trade Evaluation Logic**:
```go
func EvaluateResult(direction Direction, referenceClose, exitClose decimal.Decimal) Result {
    comparison := exitClose.Cmp(referenceClose)
    
    switch direction {
    case DirectionUp:
        if comparison > 0 {  // exit > reference (strictly greater)
            return ResultWon
        }
        return ResultLost  // exit <= reference (includes tie)
    case DirectionDown:
        if comparison < 0 {  // exit < reference (strictly less)
            return ResultWon
        }
        return ResultLost  // exit >= reference (includes tie)
    }
    
    return ResultLost  // Fallback
}
```

### 6.3 GBM Module

**Purpose**: Geometric Brownian Motion price series generation algorithm

**Files**: `gbm/generator.go`, `gbm/candle.go`, `gbm/rng.go`

**GBM Algorithm**:
```go
type GBMGenerator interface {
    GenerateSeries(params InstrumentParams, count int) ([]Candle, error)
    GenerateContinuation(params InstrumentParams, referenceClose decimal.Decimal, count int) ([]Candle, error)
}

type InstrumentParams struct {
    Volatility   decimal.Decimal
    InitialValue decimal.Decimal
    InterestRate decimal.Decimal
    QuantoDrift  decimal.Decimal
    Precision    decimal.Decimal
}

type Candle struct {
    Open  decimal.Decimal
    High  decimal.Decimal
    Low   decimal.Decimal
    Close decimal.Decimal
}
```

**GBM Formula Implementation**:
```go
// GBM discrete step: S(t+dt) = S(t) * exp((mu - sigma^2/2)*dt + sigma*sqrt(dt)*Z)
// Where: mu = interest rate, sigma = volatility, Z = standard normal random
// For our case: mu = 0, sigma = volatility from instrument
// dt = 1 (synthetic time unit)

func (g *generator) nextPrice(currentPrice decimal.Decimal, params InstrumentParams) decimal.Decimal {
    sigma := params.Volatility.InexactFloat64()
    z := g.rng.NormFloat64()  // Standard normal random
    
    // Calculate log return
    drift := -0.5 * sigma * sigma  // Risk-neutral drift
    diffusion := sigma * z
    logReturn := drift + diffusion
    
    // Apply to price
    multiplier := math.Exp(logReturn)
    newPrice := currentPrice.Mul(decimal.NewFromFloat(multiplier))
    
    // Apply precision rounding
    return newPrice.Round(int32(params.Precision.Exponent() * -1))
}
```

**Candle Construction**:
```go
func (g *generator) generateCandle(openPrice decimal.Decimal, params InstrumentParams) Candle {
    // Generate 4 sub-ticks for OHLC
    prices := make([]decimal.Decimal, 4)
    prices[0] = openPrice
    
    current := openPrice
    for i := 1; i < 4; i++ {
        current = g.nextPrice(current, params)
        prices[i] = current
    }
    
    closePrice := prices[3]
    
    // Find high and low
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
    
    return Candle{
        Open:  openPrice,
        High:  high,
        Low:   low,
        Close: closePrice,
    }
}
```

**RNG Seeding**:
```go
func NewCryptoSeededRNG() *rand.Rand {
    var seed int64
    binary.Read(cryptorand.Reader, binary.BigEndian, &seed)
    return rand.New(rand.NewSource(seed))
}
```

### 6.4 Repository Layer

**Purpose**: Database operations for proposals and contracts

**Files**: `repository/repository.go`, `repository/proposal_repository.go`, `repository/contract_repository.go`, `repository/queries.go`

**Repository Interface**:
```go
type TradingRepository interface {
    // Proposal operations
    CreateProposal(ctx context.Context, proposal *models.Proposal) error
    GetProposal(ctx context.Context, proposalID string) (*models.Proposal, error)
    GetProposalByAccount(ctx context.Context, accountID string) (*models.Proposal, error)
    DeleteProposal(ctx context.Context, proposalID string) error
    DeleteProposalByAccount(ctx context.Context, accountID string) error
    
    // Contract operations
    CreateContract(ctx context.Context, contract *models.Contract) error
    GetContract(ctx context.Context, contractID string) (*models.Contract, error)
    ListContracts(ctx context.Context, accountID string, filters ContractFilters) ([]models.ContractSummary, int, error)
    GetAccountStats(ctx context.Context, accountID string) (*models.AccountStats, error)
    
    // Transaction management
    WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type ContractFilters struct {
    DateFrom *time.Time
    DateTo   *time.Time
    Series   *string
    Result   *models.Result
    Limit    int
    Offset   int
}
```

**Key Operations**:

| Operation | Isolation | Description |
|-----------|-----------|-------------|
| `CreateProposal` | READ COMMITTED | Insert new proposal |
| `GetProposal` | READ COMMITTED | Fetch by ID with expiry check |
| `DeleteProposalByAccount` | READ COMMITTED | Remove existing for one-per-account |
| `CreateContract` | SERIALIZABLE | Insert contract with 40 candles |
| `ListContracts` | READ COMMITTED | Paginated query with filters |
| `GetAccountStats` | READ COMMITTED | Aggregate stats query |
| `WithTransaction` | SERIALIZABLE | Wrap trade execution atomically |

**JSONB Handling for Candles**:
```go
type CandleArray []Candle

func (c CandleArray) Value() (driver.Value, error) {
    return json.Marshal(c)
}

func (c *CandleArray) Scan(value interface{}) error {
    if value == nil {
        *c = nil
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        return errors.New("type assertion to []byte failed")
    }
    return json.Unmarshal(bytes, c)
}
```

### 6.5 Models Layer

**Purpose**: Domain entities and error definitions

**Files**: `models/proposal.go`, `models/contract.go`, `models/candle.go`, `models/direction.go`, `models/result.go`, `models/errors.go`

**Proposal Model**:
```go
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

func (p *Proposal) IsExpired() bool {
    return time.Now().After(p.ExpiresAt)
}
```

**Contract Model**:
```go
type Contract struct {
    ID                   string          `db:"id"`
    AccountID            string          `db:"account_id"`
    ProposalID           string          `db:"proposal_id"`
    Stake                decimal.Decimal `db:"stake"`
    Series               string          `db:"series"`
    Direction            Direction       `db:"direction"`
    Result               Result          `db:"result"`
    Payout               decimal.Decimal `db:"payout"`
    Profit               decimal.Decimal `db:"profit"`
    ReferenceClose       decimal.Decimal `db:"reference_close"`
    ExitClose            decimal.Decimal `db:"exit_close"`
    SnapshotCandles      CandleArray     `db:"snapshot_candles"`
    ContinuationCandles  CandleArray     `db:"continuation_candles"`
    CreatedAt            time.Time       `db:"created_at"`
    ExecutedAt           time.Time       `db:"executed_at"`
}
```

**Direction Enum**:
```go
type Direction string

const (
    DirectionUp   Direction = "up"
    DirectionDown Direction = "down"
)

func ParseDirection(s string) (Direction, error) {
    switch s {
    case "up":
        return DirectionUp, nil
    case "down":
        return DirectionDown, nil
    default:
        return "", ErrInvalidDirection
    }
}
```

**Result Enum**:
```go
type Result string

const (
    ResultWon  Result = "won"
    ResultLost Result = "lost"
)
```

**Domain Errors**:
```go
var (
    // Proposal errors
    ErrProposalNotFound = errors.New("proposal not found")
    ErrProposalExpired  = errors.New("proposal has expired")
    ErrProposalUsed     = errors.New("proposal already used")
    
    // Validation errors
    ErrInvalidStake     = errors.New("invalid stake amount")
    ErrInvalidSeries    = errors.New("invalid series")
    ErrInvalidDirection = errors.New("invalid direction")
    
    // Balance errors
    ErrInsufficientBalance = errors.New("insufficient balance")
    
    // Contract errors
    ErrContractNotFound = errors.New("contract not found")
    ErrAccessDenied     = errors.New("access denied")
    
    // Filter errors
    ErrInvalidDateRange   = errors.New("invalid date range")
    ErrLimitExceeded      = errors.New("limit exceeded maximum")
    ErrInvalidSeriesFilter = errors.New("invalid series filter")
    ErrInvalidResultFilter = errors.New("invalid result filter")
)
```

---

## 7. DATA ARCHITECTURE

### 7.1 Database Schema

**proposals table**:
```sql
CREATE TABLE proposals (
    id VARCHAR(50) PRIMARY KEY,
    account_id VARCHAR(20) NOT NULL,
    stake DECIMAL(15,2) NOT NULL,
    series VARCHAR(20) NOT NULL,
    payout DECIMAL(15,2) NOT NULL,
    candles JSONB NOT NULL,
    reference_close DECIMAL(20,3) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_stake_positive CHECK (stake > 0),
    CONSTRAINT chk_stake_max CHECK (stake <= 1000.00),
    CONSTRAINT chk_series_valid CHECK (series IN ('Vol50', 'Vol100', 'Vol200', 'Vol300'))
);

-- One active proposal per account
CREATE UNIQUE INDEX idx_proposals_account ON proposals(account_id);

-- Cleanup expired proposals
CREATE INDEX idx_proposals_expires ON proposals(expires_at);
```

**contracts table**:
```sql
CREATE TABLE contracts (
    id VARCHAR(50) PRIMARY KEY,
    account_id VARCHAR(20) NOT NULL,
    proposal_id VARCHAR(50) NOT NULL,
    stake DECIMAL(15,2) NOT NULL,
    series VARCHAR(20) NOT NULL,
    direction VARCHAR(10) NOT NULL,
    result VARCHAR(10) NOT NULL,
    payout DECIMAL(15,2) NOT NULL,
    profit DECIMAL(15,2) NOT NULL,
    reference_close DECIMAL(20,3) NOT NULL,
    exit_close DECIMAL(20,3) NOT NULL,
    snapshot_candles JSONB NOT NULL,
    continuation_candles JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    executed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_direction_valid CHECK (direction IN ('up', 'down')),
    CONSTRAINT chk_result_valid CHECK (result IN ('won', 'lost'))
);

-- Portfolio queries
CREATE INDEX idx_contracts_account ON contracts(account_id);
CREATE INDEX idx_contracts_account_executed ON contracts(account_id, executed_at DESC);
CREATE INDEX idx_contracts_account_series ON contracts(account_id, series);
CREATE INDEX idx_contracts_account_result ON contracts(account_id, result);
```

### 7.2 Data Integrity Rules

| Rule | Enforcement |
|------|-------------|
| Stake > 0 and <= 1000 | CHECK constraint + validation |
| Valid series values | CHECK constraint + validation |
| Valid direction values | CHECK constraint + validation |
| Valid result values | CHECK constraint |
| One proposal per account | UNIQUE index |
| 20 candles in proposal | Application logic |
| 40 candles in contract | Application logic |

### 7.3 JSONB Candle Structure

Each candle stored as JSON object:
```json
{
    "open": "50123.456",
    "high": "50234.567",
    "low": "50012.345",
    "close": "50189.012"
}
```

Proposal candles array: 20 elements
Contract snapshot_candles: 20 elements
Contract continuation_candles: 20 elements

### 7.4 Migration Strategy

- Use golang-migrate/migrate for schema migrations
- Migrations version-numbered in `schema_migrations` table
- Each migration has up/down scripts
- Proposals table cleanup job runs hourly for expired entries

---

## 8. SECURITY ARCHITECTURE

### 8.1 Authentication

**V1 Model** (as per API specification):
- No JWT authentication in V1
- Account-based access control via `account_id` parameter
- Ownership verification for contract access

### 8.2 Authorization

| Operation | V1 Authorization |
|-----------|-----------------|
| Create Proposal | Account must exist |
| Execute Trade | Proposal must belong to executing account |
| List Contracts | Account ID in path = requesting account |
| Get Contract | account_id query param must match contract owner |
| Get Summary | Account ID in path = requesting account |

### 8.3 Data Protection

| Protection | Implementation |
|------------|----------------|
| TLS | Required for all connections (TLS 1.3+) |
| SQL Injection | Parameterized queries via sqlx |
| Input Validation | Struct validation tags + business logic |
| Proposal ID Unpredictability | UUID v4 generation |
| Contract ID Unpredictability | UUID v4 generation |

### 8.4 API Security

| Measure | Implementation |
|---------|----------------|
| Rate Limiting | 10/minute per account for proposals/trades |
| Rate Limiting | 60/minute per account for portfolio queries |
| Request Validation | go-playground/validator |
| Content-Type | Enforced application/json |
| Request Size | Max 1MB body size |

---

## 9. PERFORMANCE & SCALABILITY

### 9.1 Performance Requirements

| Metric | Target | Measurement |
|--------|--------|-------------|
| Create Proposal | < 150ms p95 | Includes GBM generation, balance check |
| Execute Trade | < 200ms p95 | Includes full atomic transaction |
| List Contracts | < 100ms p95 | Paginated, indexed queries |
| Get Summary | < 100ms p95 | Aggregate queries |
| GBM Generation | < 50ms | 20 candles generation |
| Throughput | 100 req/s | All endpoints combined |

### 9.2 Scalability Strategy

**V1 Approach** (Modular Monolith):
- Service is part of the main application
- Single PostgreSQL instance
- Connection pooling via pgxpool (max 25 connections)
- No caching layer required for V1

**Future Considerations**:
- Redis cache for instrument lookups
- Read replica for portfolio queries
- Proposal cleanup as background job
- GBM generation as separate goroutine pool

### 9.3 Connection Management

```go
type PoolConfig struct {
    MaxConnections      int           // 25
    MinConnections      int           // 5
    MaxConnIdleTime     time.Duration // 30 minutes
    MaxConnLifetime     time.Duration // 1 hour
    HealthCheckInterval time.Duration // 1 minute
}
```

### 9.4 GBM Performance

- Pre-seed RNG at service startup
- Use float64 for intermediate calculations
- Convert to Decimal only for final result
- Avoid allocations in hot path

---

## 10. ERROR HANDLING & RESILIENCE

### 10.1 Error Categories

| Category | Handling | Retry |
|----------|----------|-------|
| Validation Errors | Return 400 with details | No |
| Proposal Not Found | Return 400/404 | No |
| Proposal Expired | Return 410 | No (create new proposal) |
| Proposal Used | Return 409 | No |
| Insufficient Balance | Return 402 | No (add funds) |
| Contract Not Found | Return 404 | No |
| Access Denied | Return 403 | No |
| Database Errors | Log, return 500 | Yes (internal) |
| Serialization Conflicts | Auto-retry up to 3 times | Yes |
| Accounts Service Errors | Propagate or return 500 | Depends on error |
| Market Service Errors | Return 500 | No |

### 10.2 Serialization Conflict Handling

```go
func (s *service) withRetry(ctx context.Context, fn func() error) error {
    maxRetries := 3
    for attempt := 0; attempt < maxRetries; attempt++ {
        err := fn()
        if err == nil {
            return nil
        }
        if !isSerializationError(err) {
            return err
        }
        // Exponential backoff: 10ms, 20ms, 40ms
        time.Sleep(time.Duration(10<<attempt) * time.Millisecond)
    }
    return ErrMaxRetriesExceeded
}
```

### 10.3 Trade Execution Atomicity

The trade execution is wrapped in a SERIALIZABLE transaction:
1. Validate proposal exists and not expired
2. Debit stake from account (via accounts module)
3. Generate continuation candles
4. Evaluate result
5. Credit payout or record zero (via accounts module)
6. Create contract record
7. Delete proposal

If any step fails, the entire transaction rolls back.

### 10.4 Monitoring Points

| Metric | Type | Alert Threshold |
|--------|------|-----------------|
| `trading.proposals.created` | Counter | - |
| `trading.trades.executed` | Counter | - |
| `trading.trades.won` | Counter | - |
| `trading.trades.lost` | Counter | - |
| `trading.requests.errors` | Counter | > 1% error rate |
| `trading.requests.duration` | Histogram | p95 > 200ms |
| `trading.proposals.expired` | Counter | Tracking metric |
| `trading.gbm.duration` | Histogram | p95 > 50ms |

---

## 11. EXTERNAL DEPENDENCIES

### 11.1 Internal Module Dependencies

**Accounts Module** (consumed via internal API):

| Function | Purpose | Priority |
|----------|---------|----------|
| `GetBalance(accountID)` | Validate funds before proposal | Critical |
| `DebitAccount(accountID, amount, refID)` | Deduct stake for trade | Critical |
| `CreditAccount(accountID, amount, refID)` | Credit payout on win | Critical |
| `RecordZeroPayout(accountID, refID)` | Record loss transaction | Critical |

**Market Module** (consumed via internal API):

| Function | Purpose | Priority |
|----------|---------|----------|
| `GetInstrumentParams(symbol)` | Get volatility for GBM | Critical |
| `IsInstrumentActive(symbol)` | Validate tradeable | Critical |

### 11.2 Go Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| github.com/gin-gonic/gin | v1.9+ | HTTP framework |
| github.com/jmoiron/sqlx | v1.3+ | SQL toolkit |
| github.com/lib/pq | v1.10+ | PostgreSQL driver |
| github.com/shopspring/decimal | v1.3+ | Decimal arithmetic |
| github.com/google/uuid | v1.3+ | UUID generation |
| github.com/go-playground/validator/v10 | v10+ | Struct validation |
| github.com/rs/zerolog | v1.29+ | Structured logging |
| github.com/kelseyhightower/envconfig | v1.4+ | Configuration |

---

## 12. DEPLOYMENT REQUIREMENTS

### 12.1 Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `PORT` | No | 8080 | HTTP server port |
| `LOG_LEVEL` | No | info | Logging level (debug, info, warn, error) |
| `DB_MAX_CONNECTIONS` | No | 25 | Maximum database connections |
| `DB_MIN_CONNECTIONS` | No | 5 | Minimum database connections |
| `PROPOSAL_TTL_MINUTES` | No | 5 | Proposal expiration time |
| `ENABLE_MIGRATIONS` | No | true | Run migrations on startup |

### 12.2 Health Check Endpoint

**Path**: `/health`  
**Method**: GET  
**Expected Response**:
```json
{
    "status": "healthy",
    "service": "trading",
    "database": "connected",
    "dependencies": {
        "accounts": "available",
        "market": "available"
    },
    "timestamp": "2026-01-19T14:00:00.000Z"
}
```

**Health Check Logic**:
1. Verify database connectivity (ping)
2. Verify accounts module accessible
3. Verify market module accessible
4. Return status based on all checks passing

### 12.3 Startup Dependencies

| Dependency | Check | Action |
|------------|-------|--------|
| PostgreSQL | Connection test | Retry with backoff, fail after 30s |
| Accounts Module | Interface available | Required for trade execution |
| Market Module | Interface available | Required for GBM parameters |
| Migrations | Run pending | Apply all pending migrations |

### 12.4 Database Initialization

1. Create database `swipe_game_db` if not exists
2. Run all migrations from `migrations/` directory
3. Verify `proposals` table exists
4. Verify `contracts` table exists
5. No seed data required

### 12.5 Container Configuration

**Dockerfile** (when running standalone):
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /trading ./cmd/trading

FROM alpine:3.18
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /trading .
COPY migrations ./migrations
EXPOSE 8080
CMD ["./trading"]
```

**Resource Requirements**:
| Resource | Request | Limit |
|----------|---------|-------|
| CPU | 200m | 1000m |
| Memory | 256Mi | 512Mi |

---

## 13. DEVELOPMENT GUIDELINES

### 13.1 Code Organization

- **Package naming**: Lowercase, single word (handlers, service, repository, models, gbm)
- **File naming**: Snake_case with component suffix (proposal_handler.go, execute_service.go)
- **Interface location**: Define in consuming package (service interface in service.go)
- **Error handling**: Wrap errors with context using fmt.Errorf
- **GBM isolation**: Keep price generation in separate gbm package for testing

### 13.2 Testing Strategy

**Coverage Target**: 70% minimum (per workspace preferences)

| Test Type | Location | Focus |
|-----------|----------|-------|
| Unit Tests | `*_test.go` in each package | Individual functions |
| GBM Tests | `gbm/generator_test.go` | Algorithm correctness |
| Integration Tests | `tests/integration_test.go` | Full request flow |
| Repository Tests | `repository/*_test.go` | SQL operations with sqlmock |

**Test Case IDs**:

| Test ID | Description | Type |
|---------|-------------|------|
| TC-TR-P1A | Create proposal with valid stake and series | Unit |
| TC-TR-P2B | Create proposal with insufficient balance | Unit |
| TC-TR-P3C | Create proposal invalidates existing proposal | Unit |
| TC-TR-P4D | Create proposal with invalid stake range | Unit |
| TC-TR-P5E | Create proposal with invalid series | Unit |
| TC-TR-E1F | Execute trade with valid proposal UP direction | Unit |
| TC-TR-E2G | Execute trade with valid proposal DOWN direction | Unit |
| TC-TR-E3H | Execute trade with expired proposal | Unit |
| TC-TR-E4I | Execute trade with already used proposal | Unit |
| TC-TR-E5J | Execute trade WIN condition (UP, price increased) | Unit |
| TC-TR-E6K | Execute trade WIN condition (DOWN, price decreased) | Unit |
| TC-TR-E7L | Execute trade LOSS condition (TIE) | Unit |
| TC-TR-E8M | Execute trade payout calculation | Unit |
| TC-TR-C1N | List contracts with no filters | Unit |
| TC-TR-C2O | List contracts with date range filter | Unit |
| TC-TR-C3P | List contracts with series filter | Unit |
| TC-TR-C4Q | List contracts with result filter | Unit |
| TC-TR-C5R | List contracts with pagination | Unit |
| TC-TR-C6S | Get contract by ID with ownership | Unit |
| TC-TR-C7T | Get contract by ID access denied | Unit |
| TC-TR-S1U | Get account summary with trades | Unit |
| TC-TR-S2V | Get account summary empty | Unit |
| TC-TR-G1W | GBM generates 20 valid candles | Unit |
| TC-TR-G2X | GBM continuation from reference close | Unit |
| TC-TR-G3Y | GBM respects volatility parameters | Unit |
| TC-TR-I1Z | Full trade flow integration | Integration |
| TC-TR-I2A | Concurrent trade execution atomicity | Integration |

### 13.3 Coding Standards

- Use `golangci-lint` with default configuration
- Run `gofmt` before committing
- All exported functions must have documentation comments
- Errors should be handled explicitly, never ignored
- Use context.Context for cancellation and timeouts

### 13.4 Git Workflow

- Feature branches: `feature/TR-xxx-description`
- PR size: < 400 lines of code changes
- Require 1 reviewer approval
- CI must pass before merge

---

## 14. IMPLEMENTATION ORDER

### Phase 1: Foundation (Day 1)
1. Project setup (directories, go.mod integration)
2. Configuration loading
3. Domain models (Proposal, Contract, Candle, Direction, Result)
4. Error definitions
5. Database migrations

### Phase 2: GBM Module (Day 1-2)
1. RNG with crypto seeding
2. GBM price generation algorithm
3. Candle construction
4. Unit tests for GBM correctness

### Phase 3: Repository Layer (Day 2)
1. Proposal repository (Create, Get, Delete)
2. Contract repository (Create, Get, List)
3. Account stats query
4. Transaction wrapper for SERIALIZABLE
5. Unit tests with sqlmock

### Phase 4: Service Layer (Day 3-4)
1. Proposal service with balance validation
2. Payout calculator
3. Trade evaluation logic
4. Trade execution service with atomicity
5. Portfolio service with filters
6. Summary statistics
7. Unit tests with mocked dependencies

### Phase 5: Handlers Layer (Day 4-5)
1. Handler struct and router setup
2. Create proposal handler
3. Execute trade handler
4. List contracts handler
5. Get contract handler
6. Get summary handler
7. Health endpoint
8. Error response formatting

### Phase 6: Integration & Polish (Day 5)
1. Integration with accounts module
2. Integration with market module
3. Integration tests
4. Logging and metrics
5. Final testing and review

---

## 15. API REFERENCE

### 15.1 Public API Summary

| Endpoint ID | Method | Path | Description |
|-------------|--------|------|-------------|
| API-TR-P1A | POST | `/v1/accounts/{account_id}/proposals` | Create trade proposal |
| API-TR-E2B | POST | `/v1/proposals/{proposal_id}/execute` | Execute trade |
| API-TR-L3C | GET | `/v1/accounts/{account_id}/contracts` | List contracts |
| API-TR-S4D | GET | `/v1/accounts/{account_id}/summary` | Get account summary |
| API-TR-C5E | GET | `/v1/contracts/{contract_id}` | Get contract details |

See [`workspace/output/api/trading_public.md`](../api/trading_public.md) for full API specification.

### 15.2 Consumed Internal APIs

**From Accounts Module**:

| Function | Signature | Purpose |
|----------|-----------|---------|
| GetBalance | `(ctx, accountID) (Decimal, error)` | Validate funds |
| DebitAccount | `(ctx, accountID, amount, refID) (*Transaction, error)` | Deduct stake |
| CreditAccount | `(ctx, accountID, amount, refID) (*Transaction, error)` | Credit payout |
| RecordZeroPayout | `(ctx, accountID, refID) (*Transaction, error)` | Record loss |

**From Market Module**:

| Function | Signature | Purpose |
|----------|-----------|---------|
| GetInstrumentParams | `(symbol) (*InstrumentParams, error)` | GBM parameters |
| IsInstrumentActive | `(symbol) (bool, error)` | Validate tradeable |

---

## CHANGELOG

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial service specification |
