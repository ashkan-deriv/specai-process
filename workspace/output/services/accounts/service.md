# Accounts Service Specification

**Service ID**: SVC-AC-K3M  
**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

## 1. OVERVIEW

The Accounts service manages trading accounts and all financial operations within the Swipe Game platform. It serves as the single source of truth for account balances, deposits, withdrawals, and the complete transaction audit trail. This foundational module has no dependencies on other services but provides internal APIs consumed by the Trading module for stake deduction and payout credits.

**Domain Alignment**: Accounts Domain (DOM-AC-K3M)  
**Bounded Context**: Account lifecycle, balance management, financial transactions

---

## 2. TECH STACK

| Technology | Choice | Rationale |
|------------|--------|-----------|
| **Language** | Go 1.21+ | Workspace preference; excellent concurrency, strong typing, fast compilation |
| **Web Framework** | Gin | Workspace preference; lightweight, fast, idiomatic Go, excellent middleware support |
| **Database** | PostgreSQL 15+ | Workspace preference; ACID compliance critical for financial operations, SERIALIZABLE isolation support |
| **ORM/Query** | sqlx | Lightweight SQL toolkit, full control over queries, better performance than heavy ORMs |
| **Validation** | go-playground/validator | Standard Go validation library, struct tag based |
| **UUID Generation** | google/uuid | Reliable UUID v4 generation for idempotency keys |
| **Logging** | zerolog | High-performance structured logging |
| **Configuration** | envconfig | Simple environment-based configuration |
| **Testing** | testify + sqlmock | Standard Go testing with assertions and database mocking |

---

## 3. USER STORY COVERAGE

| Story ID | Summary | Component |
|----------|---------|-----------|
| US-AC-T1A | View current account balance | Handlers/Service |
| US-AC-T2B | Balance updates after trade result | Service (Internal API) |
| US-AC-A1A | Create new trading account | Handlers/Service/Repository |
| US-AC-A2B | Unique ID with SW prefix | Service (ID generation) |
| US-AC-A3C | Set account currency at creation | Handlers/Service |
| US-AC-A4D | Optional external_id for broker | Handlers/Service |
| US-AC-A5E | Query account balance | Handlers/Service |
| US-AC-A6F | Deposit funds to account | Handlers/Service/Repository |
| US-AC-A7G | Withdraw funds from account | Handlers/Service/Repository |
| US-AC-A8H | Reject withdrawal if insufficient balance | Service |
| US-AC-A9I | Deposit idempotency | Service/Repository |
| US-AC-A10J | Withdraw idempotency | Service/Repository |
| US-AC-A11K | Create transaction record | Service/Repository |
| US-AC-A12L | Response with balance and transaction ID | Handlers |
| US-AC-A13M | STAKE and PAYOUT transactions for trades | Service (Internal API) |
| US-AC-A14N | Immutable transaction records | Repository |
| US-XU-F1A | Deposit immediately available | Service |
| US-XU-F2B | Real-time balance consistency | Service/Repository |

---

## 4. ARCHITECTURE DESIGN

### 4.1 Design Rationale

The Accounts service follows a **standard layered architecture** appropriate for a Score 5 PRD complexity:

```
┌─────────────────────────────────────────────┐
│              HTTP Layer (Gin)               │
│  ┌─────────────────────────────────────┐    │
│  │           Handlers Layer            │    │
│  │  - Request parsing & validation     │    │
│  │  - Response formatting              │    │
│  │  - Error mapping to HTTP codes      │    │
│  └─────────────────────────────────────┘    │
│                     │                       │
│  ┌─────────────────────────────────────┐    │
│  │           Service Layer             │    │
│  │  - Business logic                   │    │
│  │  - Account ID generation            │    │
│  │  - Balance validation               │    │
│  │  - Idempotency handling             │    │
│  │  - Internal API implementation      │    │
│  └─────────────────────────────────────┘    │
│                     │                       │
│  ┌─────────────────────────────────────┐    │
│  │          Repository Layer           │    │
│  │  - Database operations              │    │
│  │  - Transaction management           │    │
│  │  - SERIALIZABLE isolation           │    │
│  └─────────────────────────────────────┘    │
│                     │                       │
│  ┌─────────────────────────────────────┐    │
│  │           PostgreSQL                │    │
│  └─────────────────────────────────────┘    │
└─────────────────────────────────────────────┘
```

**Why This Structure**:
1. **Clear separation of concerns**: Each layer has distinct responsibilities
2. **Testability**: Layers can be tested independently with mocks
3. **Maintainability**: Changes in one layer don't cascade to others
4. **Consistency**: Matches patterns across the modular monolith

### 4.2 Data Flow

**Public API Request Flow**:
```
Client → Gin Router → Handler → Service → Repository → PostgreSQL
                                    ↓
                              Response ← Handler ← Service ← Repository
```

**Internal API Call Flow** (from Trading module):
```
Trading Module → Service Interface → Service → Repository → PostgreSQL
                                        ↓
                              Response ← Service ← Repository
```

### 4.3 Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| **SW-prefixed sequential IDs** | Human-readable account identifiers, easy to communicate |
| **Decimal strings for money** | Avoids floating-point precision issues in JSON |
| **SERIALIZABLE isolation** | Prevents double-spend and ensures atomic balance updates |
| **Append-only transactions** | Immutable audit trail, no UPDATE/DELETE on transactions |
| **Idempotency via UUID keys** | Safe retries without duplicate operations |

---

## 5. DIRECTORY STRUCTURE

```
accounts/
├── cmd/
│   └── accounts/
│       └── main.go              # Application entry point (when standalone)
├── handlers/
│   ├── handlers.go              # Handler struct and constructor
│   ├── account_handler.go       # Create, Get account endpoints
│   ├── deposit_handler.go       # Deposit endpoint
│   ├── withdraw_handler.go      # Withdraw endpoint
│   └── dto.go                   # Request/Response DTOs
├── service/
│   ├── service.go               # Service interface and constructor
│   ├── account_service.go       # Account creation, lookup logic
│   ├── deposit_service.go       # Deposit business logic
│   ├── withdraw_service.go      # Withdraw business logic
│   ├── internal_api.go          # Internal API for trading module
│   └── id_generator.go          # SW-prefixed ID generation
├── repository/
│   ├── repository.go            # Repository interface and constructor
│   ├── account_repository.go    # Account CRUD operations
│   ├── transaction_repository.go # Transaction operations
│   └── queries.go               # SQL query constants
├── models/
│   ├── account.go               # Account domain model
│   ├── transaction.go           # Transaction domain model
│   └── errors.go                # Domain-specific errors
├── config/
│   └── config.go                # Configuration struct and loading
├── migrations/
│   ├── 001_create_accounts.up.sql
│   ├── 001_create_accounts.down.sql
│   ├── 002_create_transactions.up.sql
│   └── 002_create_transactions.down.sql
├── tests/
│   ├── handler_test.go          # Handler unit tests
│   ├── service_test.go          # Service unit tests
│   ├── repository_test.go       # Repository unit tests
│   └── integration_test.go      # Integration tests
├── Dockerfile
├── README.md
└── go.mod
```

---

## 6. MODULE/COMPONENT SPECIFICATIONS

### 6.1 Handlers Layer

**Purpose**: HTTP request handling, validation, and response formatting

**Files**: [`handlers/handlers.go`](workspace/output/services/accounts/handlers/handlers.go), [`handlers/account_handler.go`](workspace/output/services/accounts/handlers/account_handler.go), [`handlers/deposit_handler.go`](workspace/output/services/accounts/handlers/deposit_handler.go), [`handlers/withdraw_handler.go`](workspace/output/services/accounts/handlers/withdraw_handler.go), [`handlers/dto.go`](workspace/output/services/accounts/handlers/dto.go)

**Core Functionality**:

| Handler | Endpoint | Description |
|---------|----------|-------------|
| `CreateAccount` | POST `/v1/accounts` | Validates request, calls service, returns 201 |
| `GetAccount` | GET `/v1/accounts/{account_id}` | Validates path param, calls service, returns 200 |
| `Deposit` | POST `/v1/accounts/{account_id}/deposit` | Validates amount/idempotency key, calls service |
| `Withdraw` | POST `/v1/accounts/{account_id}/withdraw` | Validates amount/idempotency key, calls service |
| `Health` | GET `/health` | Returns service health status |

**Request DTOs**:
```go
type CreateAccountRequest struct {
    Currency   string `json:"currency" validate:"required,len=3,uppercase"`
    ExternalID string `json:"external_id,omitempty" validate:"max=100"`
}

type DepositRequest struct {
    Amount         string `json:"amount" validate:"required,decimal"`
    IdempotencyKey string `json:"idempotency_key" validate:"required,uuid4"`
}

type WithdrawRequest struct {
    Amount         string `json:"amount" validate:"required,decimal"`
    IdempotencyKey string `json:"idempotency_key" validate:"required,uuid4"`
}
```

**Response DTOs**:
```go
type AccountResponse struct {
    ID         string  `json:"id"`
    Currency   string  `json:"currency"`
    Balance    string  `json:"balance"`
    ExternalID *string `json:"external_id"`
    CreatedAt  string  `json:"created_at"`
}

type TransactionResponse struct {
    TransactionID string `json:"transaction_id"`
    AccountID     string `json:"account_id"`
    Type          string `json:"type"`
    Amount        string `json:"amount"`
    BalanceAfter  string `json:"balance_after"`
    ReferenceID   string `json:"reference_id"`
    CreatedAt     string `json:"created_at"`
}
```

**Error Mapping**:
| Domain Error | HTTP Status | Error Code |
|--------------|-------------|------------|
| `ErrInvalidCurrency` | 400 | ERR-AC-V2L |
| `ErrExternalIDTooLong` | 400 | ERR-AC-X5N |
| `ErrInvalidAmount` | 400 | ERR-AC-A7B |
| `ErrInvalidIdempotencyKey` | 400 | ERR-AC-B8C |
| `ErrInsufficientBalance` | 402 | ERR-AC-F2G |
| `ErrAccountNotFound` | 404 | ERR-AC-K8M |
| `ErrIdempotencyConflict` | 409 | ERR-AC-D1E |
| Internal errors | 500 | ERR-AC-S9Q |

### 6.2 Service Layer

**Purpose**: Business logic, validation rules, and internal API implementation

**Files**: [`service/service.go`](workspace/output/services/accounts/service/service.go), [`service/account_service.go`](workspace/output/services/accounts/service/account_service.go), [`service/deposit_service.go`](workspace/output/services/accounts/service/deposit_service.go), [`service/withdraw_service.go`](workspace/output/services/accounts/service/withdraw_service.go), [`service/internal_api.go`](workspace/output/services/accounts/service/internal_api.go), [`service/id_generator.go`](workspace/output/services/accounts/service/id_generator.go)

**Service Interface**:
```go
type AccountService interface {
    // Public API
    CreateAccount(ctx context.Context, currency string, externalID *string) (*models.Account, error)
    GetAccount(ctx context.Context, accountID string) (*models.Account, error)
    Deposit(ctx context.Context, accountID string, amount decimal.Decimal, idempotencyKey string) (*models.Transaction, error)
    Withdraw(ctx context.Context, accountID string, amount decimal.Decimal, idempotencyKey string) (*models.Transaction, error)
    
    // Internal API (for trading module)
    GetBalance(ctx context.Context, accountID string) (decimal.Decimal, error)
    DebitAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (*models.Transaction, error)
    CreditAccount(ctx context.Context, accountID string, amount decimal.Decimal, refID string) (*models.Transaction, error)
    RecordZeroPayout(ctx context.Context, accountID string, refID string) (*models.Transaction, error)
}
```

**Business Rules**:

| Rule | Description | Implementation |
|------|-------------|----------------|
| Account ID Generation | Sequential with SW prefix | `SW` + padded sequential number from DB sequence |
| Currency Validation | Must be valid ISO 4217 | Allowlist check in service |
| Balance Non-Negative | Balance can never go below 0 | Pre-check before debit + DB constraint |
| Idempotency | Same key returns same result | Check existing transaction by reference_id |
| Amount Validation | Must be > 0, max 2 decimal places | Decimal parsing and validation |
| Amount Limits | Max 1,000,000.00 per operation | Upper bound check |

**Internal API for Trading Module**:

| Function | Purpose | Transaction Type |
|----------|---------|------------------|
| `GetBalance(accountID)` | Validate funds before proposal/trade | Read-only |
| `DebitAccount(accountID, amount, refID)` | Deduct stake for trade | STAKE |
| `CreditAccount(accountID, amount, refID)` | Credit payout for winning trade | PAYOUT |
| `RecordZeroPayout(accountID, refID)` | Record $0 payout for losing trade | ZERO |

### 6.3 Repository Layer

**Purpose**: Database operations with transaction management and SERIALIZABLE isolation

**Files**: [`repository/repository.go`](workspace/output/services/accounts/repository/repository.go), [`repository/account_repository.go`](workspace/output/services/accounts/repository/account_repository.go), [`repository/transaction_repository.go`](workspace/output/services/accounts/repository/transaction_repository.go), [`repository/queries.go`](workspace/output/services/accounts/repository/queries.go)

**Repository Interface**:
```go
type AccountRepository interface {
    // Account operations
    Create(ctx context.Context, account *models.Account) error
    GetByID(ctx context.Context, accountID string) (*models.Account, error)
    UpdateBalance(ctx context.Context, accountID string, newBalance decimal.Decimal) error
    GetNextID(ctx context.Context) (int64, error)
    
    // Transaction operations
    CreateTransaction(ctx context.Context, tx *models.Transaction) error
    GetTransactionByReference(ctx context.Context, accountID, referenceID string) (*models.Transaction, error)
    
    // Transaction management
    WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
```

**Key Operations**:

| Operation | Isolation | Description |
|-----------|-----------|-------------|
| `Create` | READ COMMITTED | Insert new account |
| `GetByID` | READ COMMITTED | Fetch account with balance |
| `UpdateBalance` | SERIALIZABLE | Atomic balance update |
| `CreateTransaction` | SERIALIZABLE | Insert transaction record |
| `GetTransactionByReference` | READ COMMITTED | Idempotency lookup |
| `WithTransaction` | SERIALIZABLE | Wrap operations in atomic transaction |

**SERIALIZABLE Transaction Pattern**:
```go
func (r *repository) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
    tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelSerializable,
    })
    if err != nil {
        return err
    }
    
    txCtx := context.WithValue(ctx, txKey, tx)
    if err := fn(txCtx); err != nil {
        tx.Rollback()
        return err
    }
    
    return tx.Commit()
}
```

### 6.4 Models Layer

**Purpose**: Domain entities and error definitions

**Files**: [`models/account.go`](workspace/output/services/accounts/models/account.go), [`models/transaction.go`](workspace/output/services/accounts/models/transaction.go), [`models/errors.go`](workspace/output/services/accounts/models/errors.go)

**Account Model**:
```go
type Account struct {
    ID         string          `db:"id"`
    Currency   string          `db:"currency"`
    Balance    decimal.Decimal `db:"balance"`
    ExternalID *string         `db:"external_id"`
    CreatedAt  time.Time       `db:"created_at"`
}
```

**Transaction Model**:
```go
type Transaction struct {
    ID           string          `db:"id"`
    AccountID    string          `db:"account_id"`
    Type         TransactionType `db:"type"`
    Amount       decimal.Decimal `db:"amount"`
    BalanceAfter decimal.Decimal `db:"balance_after"`
    ReferenceID  string          `db:"reference_id"`
    CreatedAt    time.Time       `db:"created_at"`
}

type TransactionType string

const (
    TxTypeDeposit  TransactionType = "DEPOSIT"
    TxTypeWithdraw TransactionType = "WITHDRAW"
    TxTypeStake    TransactionType = "STAKE"
    TxTypePayout   TransactionType = "PAYOUT"
    TxTypeZero     TransactionType = "ZERO"
)
```

**Domain Errors**:
```go
var (
    ErrAccountNotFound      = errors.New("account not found")
    ErrInsufficientBalance  = errors.New("insufficient balance")
    ErrInvalidCurrency      = errors.New("invalid currency code")
    ErrInvalidAmount        = errors.New("invalid amount format")
    ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")
    ErrIdempotencyConflict  = errors.New("idempotency key conflict")
    ErrExternalIDTooLong    = errors.New("external_id exceeds maximum length")
)
```

---

## 7. DATA ARCHITECTURE

### 7.1 Database Schema

**accounts table**:
```sql
CREATE TABLE accounts (
    id VARCHAR(20) PRIMARY KEY,
    currency CHAR(3) NOT NULL,
    balance DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    external_id VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_balance_non_negative CHECK (balance >= 0),
    CONSTRAINT chk_currency_uppercase CHECK (currency = UPPER(currency))
);

CREATE SEQUENCE account_id_seq START 1001;
CREATE INDEX idx_accounts_external_id ON accounts(external_id) WHERE external_id IS NOT NULL;
```

**transactions table**:
```sql
CREATE TABLE transactions (
    id VARCHAR(20) PRIMARY KEY,
    account_id VARCHAR(20) NOT NULL REFERENCES accounts(id),
    type VARCHAR(10) NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    balance_after DECIMAL(15,2) NOT NULL,
    reference_id VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_type_valid CHECK (type IN ('DEPOSIT', 'WITHDRAW', 'STAKE', 'PAYOUT', 'ZERO')),
    CONSTRAINT chk_amount_non_negative CHECK (amount >= 0)
);

CREATE UNIQUE INDEX idx_transactions_idempotency ON transactions(account_id, reference_id);
CREATE INDEX idx_transactions_account_id ON transactions(account_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);
```

### 7.2 Data Integrity Rules

| Rule | Enforcement |
|------|-------------|
| Balance ≥ 0 | CHECK constraint + application logic |
| Currency 3 uppercase chars | CHECK constraint + validation |
| Amount ≥ 0 | CHECK constraint + validation |
| Idempotency key unique per account | UNIQUE index |
| Valid transaction types | CHECK constraint |
| Foreign key integrity | REFERENCES constraint |

### 7.3 Migration Strategy

- Use golang-migrate/migrate for schema migrations
- Migrations are version-numbered and tracked in `schema_migrations` table
- Each migration has up/down scripts
- Migrations run automatically on service startup (configurable)

---

## 8. SECURITY ARCHITECTURE

### 8.1 Authentication

**V1 Model** (as per API specification):
- No JWT authentication in V1
- Account-based access control via `account_id`
- Deposit/withdraw protected through deployment-level access control

### 8.2 Authorization

| Operation | V1 Authorization |
|-----------|-----------------|
| Create Account | Public (rate limited) |
| Get Account | Account ID must exist |
| Deposit | Deployment-level access control |
| Withdraw | Deployment-level access control |

### 8.3 Data Protection

| Protection | Implementation |
|------------|----------------|
| TLS | Required for all connections (TLS 1.3+) |
| SQL Injection | Parameterized queries via sqlx |
| Input Validation | Struct validation tags + business logic |
| Sensitive Logging | Balance values masked in logs |

### 8.4 API Security

| Measure | Implementation |
|---------|----------------|
| Rate Limiting | Per-endpoint limits (see API spec) |
| Request Validation | go-playground/validator |
| Content-Type | Enforced application/json |
| Request Size | Max 1MB body size |

---

## 9. PERFORMANCE & SCALABILITY

### 9.1 Performance Requirements

| Metric | Target | Measurement |
|--------|--------|-------------|
| GET /accounts/{id} | < 50ms p95 | Response time |
| POST /accounts | < 100ms p95 | Response time |
| POST deposit/withdraw | < 200ms p95 | Response time (includes DB transaction) |
| Throughput | 100 req/s | All endpoints combined |

### 9.2 Scalability Strategy

**V1 Approach** (Modular Monolith):
- Service is part of the main application
- Single PostgreSQL instance
- Connection pooling via pgxpool (max 25 connections)
- No caching layer required for V1

**Future Considerations**:
- Read replica for GET operations
- Connection pool scaling
- Horizontal scaling via multiple instances (requires sticky sessions or stateless design)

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

---

## 10. ERROR HANDLING & RESILIENCE

### 10.1 Error Categories

| Category | Handling | Retry |
|----------|----------|-------|
| Validation Errors | Return 400 with details | No |
| Not Found | Return 404 | No |
| Business Logic (insufficient balance) | Return 402/409 | No |
| Database Errors | Log, return 500 | Yes (internal) |
| Serialization Conflicts | Auto-retry up to 3 times | Yes |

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

### 10.3 Monitoring Points

| Metric | Type | Alert Threshold |
|--------|------|-----------------|
| `accounts.requests.total` | Counter | - |
| `accounts.requests.errors` | Counter | > 1% error rate |
| `accounts.requests.duration` | Histogram | p95 > 200ms |
| `accounts.db.connections.active` | Gauge | > 20 |
| `accounts.balance.updates` | Counter | - |
| `accounts.idempotency.hits` | Counter | - |

---

## 11. EXTERNAL DEPENDENCIES

### 11.1 Runtime Dependencies

| Dependency | Type | Required |
|------------|------|----------|
| PostgreSQL 15+ | Database | Yes |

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
| `ENABLE_MIGRATIONS` | No | true | Run migrations on startup |

### 12.2 Health Check Endpoint

**Path**: `/health`  
**Method**: GET  
**Expected Response**:
```json
{
    "status": "healthy",
    "database": "connected",
    "timestamp": "2026-01-19T14:00:00.000Z"
}
```

**Health Check Logic**:
1. Verify database connectivity (ping)
2. Return status based on all checks passing

### 12.3 Startup Dependencies

| Dependency | Check | Action |
|------------|-------|--------|
| PostgreSQL | Connection test | Retry with backoff, fail after 30s |
| Migrations | Run pending | Apply all pending migrations |
| Sequences | Verify account_id_seq | Create if missing |

### 12.4 Database Initialization

1. Create database `swipe_game_db` if not exists
2. Run all migrations from `migrations/` directory
3. Verify `account_id_seq` sequence exists
4. Seed data: None required for accounts

### 12.5 Container Configuration

**Dockerfile**:
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /accounts ./cmd/accounts

FROM alpine:3.18
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /accounts .
COPY migrations ./migrations
EXPOSE 8080
CMD ["./accounts"]
```

**Resource Requirements**:
| Resource | Request | Limit |
|----------|---------|-------|
| CPU | 100m | 500m |
| Memory | 128Mi | 256Mi |

---

## 13. DEVELOPMENT GUIDELINES

### 13.1 Code Organization

- **Package naming**: Lowercase, single word (handlers, service, repository, models)
- **File naming**: Snake_case with component suffix (account_handler.go, deposit_service.go)
- **Interface location**: Define in consuming package (service interface in service.go)
- **Error handling**: Wrap errors with context using fmt.Errorf

### 13.2 Testing Strategy

**Coverage Target**: 70% minimum (per workspace preferences)

| Test Type | Location | Focus |
|-----------|----------|-------|
| Unit Tests | `*_test.go` in each package | Individual functions |
| Integration Tests | `tests/integration_test.go` | Full request flow |
| Repository Tests | `repository/repository_test.go` | SQL operations with sqlmock |

**Test Case IDs**:

| Test ID | Description | Type |
|---------|-------------|------|
| TC-AC-A1B | Create account with valid currency | Unit |
| TC-AC-C2D | Create account with invalid currency | Unit |
| TC-AC-E3F | Get existing account | Unit |
| TC-AC-G4H | Get non-existent account | Unit |
| TC-AC-I5J | Deposit with valid amount | Unit |
| TC-AC-K6L | Deposit idempotency - same key returns same result | Unit |
| TC-AC-M7N | Withdraw with sufficient balance | Unit |
| TC-AC-O8P | Withdraw with insufficient balance | Unit |
| TC-AC-Q9R | Withdraw idempotency | Unit |
| TC-AC-S1T | DebitAccount internal API | Unit |
| TC-AC-U2V | CreditAccount internal API | Unit |
| TC-AC-W3X | RecordZeroPayout internal API | Unit |
| TC-AC-Y4Z | Concurrent deposit atomicity | Integration |
| TC-AC-B5C | Full account lifecycle | Integration |

### 13.3 Coding Standards

- Use `golangci-lint` with default configuration
- Run `gofmt` before committing
- All exported functions must have documentation comments
- Errors should be handled explicitly, never ignored

### 13.4 Git Workflow

- Feature branches: `feature/AC-xxx-description`
- PR size: < 400 lines of code changes
- Require 1 reviewer approval
- CI must pass before merge

---

## 14. IMPLEMENTATION ORDER

### Phase 1: Foundation (Day 1)
1. Project setup (go.mod, directory structure)
2. Configuration loading
3. Database connection and migrations
4. Basic models (Account, Transaction)

### Phase 2: Repository Layer (Day 1-2)
1. Account repository (Create, GetByID)
2. Transaction repository (Create, GetByReference)
3. Transaction wrapper for SERIALIZABLE operations
4. Unit tests with sqlmock

### Phase 3: Service Layer (Day 2-3)
1. Account service (Create, Get)
2. ID generator (SW prefix)
3. Deposit service with idempotency
4. Withdraw service with balance validation
5. Unit tests with mocked repository

### Phase 4: Internal API (Day 3)
1. GetBalance implementation
2. DebitAccount implementation
3. CreditAccount implementation
4. RecordZeroPayout implementation
5. Unit tests

### Phase 5: Handlers Layer (Day 4)
1. Handler struct and router setup
2. Create account handler
3. Get account handler
4. Deposit handler
5. Withdraw handler
6. Health endpoint
7. Error response formatting

### Phase 6: Integration & Polish (Day 5)
1. Integration tests
2. Logging and metrics
3. Dockerfile
4. README documentation
5. Final testing and review

---

## CHANGELOG

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial service specification |
