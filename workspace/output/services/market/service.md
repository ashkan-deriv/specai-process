# Market Service Specification

**Service ID**: SVC-MK-Q2M  
**Service Name**: `market`  
**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

## 1. Overview

The Market service provides reference data for tradeable volatility instruments. It manages the four predefined volatility series (Vol50, Vol100, Vol200, Vol300) and their GBM parameters. This is a foundational, read-only module that serves both the frontend (via REST API) and the trading module (via internal API).

**Domain Alignment**: Market Domain (DOM-MK-Q2M)  
**Entity Owned**: Instrument (ENT-MK-Q2M)

---

## 2. Tech Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| Language | Go 1.21+ | Workspace preference; type safety and performance |
| Framework | Gin | Workspace preference; lightweight REST handling |
| Database | PostgreSQL 15+ | Workspace preference; robust reference data storage |
| DB Library | sqlx | Direct SQL with type safety; appropriate for simple queries |
| Testing | testify | Standard Go testing assertions |

**Rationale**: The market service is a simple, read-heavy reference data provider. Go with Gin provides excellent performance for high-frequency instrument lookups. PostgreSQL handles the small instrument dataset efficiently with no special features required.

---

## 3. User Story Coverage

| Story ID | Summary | Implementation |
|----------|---------|----------------|
| US-UI-T28B | View available instruments | List all instruments endpoint |
| US-UI-T29C | Select from Vol50/100/200/300 | Instrument list with parameters |
| US-UI-T30D | Default to Vol100 | `is_default` field on instrument |

---

## 4. Architecture Design

### Design Rationale

The market service uses a **simple flat structure** appropriate for its limited scope:
- Read-only reference data (no complex business logic)
- Two public endpoints and three internal functions
- Seeded data with no user modifications
- High read frequency, minimal complexity

### Component Organization

```
┌─────────────────────────────────────────────────────┐
│                   Market Module                      │
├─────────────────────────────────────────────────────┤
│  handlers/          HTTP endpoint handling           │
│  service/           Business logic + Internal API    │
│  repository/        Database operations              │
│  models/            Domain entities and errors       │
│  seed/              Initial data seeding             │
└─────────────────────────────────────────────────────┘
                          │
                          ▼
                 ┌─────────────────┐
                 │   PostgreSQL    │
                 │   instruments   │
                 └─────────────────┘
```

### Data Flow

1. **Public API Flow**: HTTP Request → Handler → Service → Repository → Database
2. **Internal API Flow**: Trading Service → Market Service Interface → Repository → Database
3. **Seed Flow**: Application Startup → Seed Logic → Repository → Database

---

## 5. Directory Structure

```
internal/market/
├── handlers/
│   └── instrument_handler.go    # HTTP endpoint handlers
├── service/
│   ├── instrument_service.go    # Business logic
│   └── service.go               # Service interface + Internal API
├── repository/
│   ├── instrument_repository.go # Database operations
│   └── repository.go            # Repository interface
├── models/
│   ├── instrument.go            # Instrument entity
│   ├── errors.go                # Domain errors
│   └── dto.go                   # Response DTOs
├── seed/
│   └── instruments.go           # Seed data definitions
└── migrations/
    └── 001_create_instruments.sql
```

---

## 6. Component Specifications

### 6.1 Handlers Package

**Purpose**: HTTP request handling for public REST API endpoints.

**File**: [`handlers/instrument_handler.go`](internal/market/handlers/instrument_handler.go)

**Core Functionality**:

| Handler | Method | Path | Description |
|---------|--------|------|-------------|
| `ListInstruments` | GET | `/v1/instruments` | List all instruments with optional `active_only` filter |
| `GetInstrument` | GET | `/v1/instruments/{symbol}` | Get single instrument by symbol |

**Request/Response Mapping**:
```go
// ListInstruments
// Query params: active_only (bool, optional)
// Response: InstrumentListResponse

// GetInstrument
// Path param: symbol (string, required)
// Response: InstrumentResponse or ErrorResponse (404)
```

**Error Handling**:
- Invalid request → 400 Bad Request (ERR-MK-B4R)
- Instrument not found → 404 Not Found (ERR-MK-N4F)
- Server error → 500 Internal Server Error (ERR-MK-S5X)

### 6.2 Service Package

**Purpose**: Business logic and internal API for instrument operations.

**Files**: 
- [`service/service.go`](internal/market/service/service.go) - Interface definition
- [`service/instrument_service.go`](internal/market/service/instrument_service.go) - Implementation

**Service Interface**:
```go
type InstrumentService interface {
    // Public API support
    ListInstruments(ctx context.Context, activeOnly bool) ([]models.Instrument, error)
    GetInstrument(ctx context.Context, symbol string) (*models.Instrument, error)
    
    // Internal API (consumed by trading module)
    GetInstrumentParams(symbol string) (*models.InstrumentParams, error)
    IsInstrumentActive(symbol string) (bool, error)
    ListActiveInstruments() ([]string, error)
}
```

**Internal API Details**:

| Function | Purpose | Consumer | Return |
|----------|---------|----------|--------|
| `GetInstrumentParams(symbol)` | Get volatility params for GBM generation | trading | InstrumentParams or error |
| `IsInstrumentActive(symbol)` | Validate instrument is tradeable | trading | bool, error |
| `ListActiveInstruments()` | Get list of active symbols | trading | []string, error |

**Business Logic**:
- No complex business rules (read-only reference data)
- Symbol lookup is case-sensitive (Vol100, not vol100)
- Active filtering returns only `is_active = true` instruments

### 6.3 Repository Package

**Purpose**: Database operations for instrument queries.

**Files**:
- [`repository/repository.go`](internal/market/repository/repository.go) - Interface
- [`repository/instrument_repository.go`](internal/market/repository/instrument_repository.go) - Implementation

**Repository Interface**:
```go
type InstrumentRepository interface {
    FindAll(ctx context.Context) ([]models.Instrument, error)
    FindAllActive(ctx context.Context) ([]models.Instrument, error)
    FindBySymbol(ctx context.Context, symbol string) (*models.Instrument, error)
    Exists(ctx context.Context, symbol string) (bool, error)
    UpsertMany(ctx context.Context, instruments []models.Instrument) error
}
```

**Query Patterns**:
- All queries are simple SELECT statements
- No complex joins or aggregations
- Minimal caching benefit due to small dataset (4 records)

### 6.4 Models Package

**Purpose**: Domain entities, errors, and DTOs.

**Files**:
- [`models/instrument.go`](internal/market/models/instrument.go) - Entity definition
- [`models/errors.go`](internal/market/models/errors.go) - Domain errors
- [`models/dto.go`](internal/market/models/dto.go) - Response structures

**Instrument Entity**:
```go
type Instrument struct {
    Symbol       string          `db:"symbol" json:"symbol"`
    Name         string          `db:"name" json:"name"`
    Description  string          `db:"description" json:"description"`
    Volatility   decimal.Decimal `db:"volatility" json:"volatility"`
    InitialValue decimal.Decimal `db:"initial_value" json:"initial_value"`
    InterestRate decimal.Decimal `db:"interest_rate" json:"interest_rate"`
    QuantoDrift  decimal.Decimal `db:"quanto_drift" json:"quanto_drift"`
    Precision    decimal.Decimal `db:"precision" json:"precision"`
    IsActive     bool            `db:"is_active" json:"is_active"`
    IsDefault    bool            `db:"is_default" json:"is_default"`
}
```

**InstrumentParams (for Internal API)**:
```go
type InstrumentParams struct {
    Symbol       string
    Volatility   decimal.Decimal
    InitialValue decimal.Decimal
    InterestRate decimal.Decimal
    QuantoDrift  decimal.Decimal
    Precision    decimal.Decimal
}
```

**Domain Errors**:
```go
var (
    ErrInstrumentNotFound = errors.New("instrument not found")
    ErrInvalidSymbol      = errors.New("invalid instrument symbol")
)
```

### 6.5 Seed Package

**Purpose**: Initial data population for instruments table.

**File**: [`seed/instruments.go`](internal/market/seed/instruments.go)

**Seed Data**:
```go
var DefaultInstruments = []models.Instrument{
    {
        Symbol:       "Vol50",
        Name:         "Volatility 50 Index",
        Description:  "Low volatility synthetic index with 50% annual volatility",
        Volatility:   decimal.NewFromFloat(0.50),
        InitialValue: decimal.NewFromInt(10000),
        InterestRate: decimal.Zero,
        QuantoDrift:  decimal.Zero,
        Precision:    decimal.NewFromFloat(0.001),
        IsActive:     true,
        IsDefault:    false,
    },
    {
        Symbol:       "Vol100",
        Name:         "Volatility 100 Index",
        Description:  "Standard volatility synthetic index with 100% annual volatility",
        Volatility:   decimal.NewFromFloat(1.00),
        InitialValue: decimal.NewFromInt(50000),
        InterestRate: decimal.Zero,
        QuantoDrift:  decimal.Zero,
        Precision:    decimal.NewFromFloat(0.001),
        IsActive:     true,
        IsDefault:    true,
    },
    {
        Symbol:       "Vol200",
        Name:         "Volatility 200 Index",
        Description:  "High volatility synthetic index with 200% annual volatility",
        Volatility:   decimal.NewFromFloat(2.00),
        InitialValue: decimal.NewFromInt(100000),
        InterestRate: decimal.Zero,
        QuantoDrift:  decimal.Zero,
        Precision:    decimal.NewFromFloat(0.001),
        IsActive:     true,
        IsDefault:    false,
    },
    {
        Symbol:       "Vol300",
        Name:         "Volatility 300 Index",
        Description:  "Extreme volatility synthetic index with 300% annual volatility",
        Volatility:   decimal.NewFromFloat(3.00),
        InitialValue: decimal.NewFromInt(200000),
        InterestRate: decimal.Zero,
        QuantoDrift:  decimal.Zero,
        Precision:    decimal.NewFromFloat(0.001),
        IsActive:     true,
        IsDefault:    false,
    },
}
```

**Seeding Strategy**:
- Upsert on application startup
- Idempotent operation (can run multiple times)
- Uses `ON CONFLICT (symbol) DO UPDATE` for PostgreSQL

---

## 7. Data Architecture

### 7.1 Database Schema

**Table**: `instruments`

```sql
CREATE TABLE instruments (
    symbol         VARCHAR(20) PRIMARY KEY,
    name           VARCHAR(100) NOT NULL,
    description    TEXT NOT NULL,
    volatility     NUMERIC(10,4) NOT NULL,
    initial_value  NUMERIC(20,4) NOT NULL,
    interest_rate  NUMERIC(10,4) NOT NULL DEFAULT 0,
    quanto_drift   NUMERIC(10,4) NOT NULL DEFAULT 0,
    precision      NUMERIC(10,6) NOT NULL DEFAULT 0.001,
    is_active      BOOLEAN NOT NULL DEFAULT true,
    is_default     BOOLEAN NOT NULL DEFAULT false,
    created_at     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Ensure only one default instrument
CREATE UNIQUE INDEX idx_instruments_default ON instruments (is_default) WHERE is_default = true;
```

### 7.2 Predefined Instrument Data

| Symbol | Name | Volatility | Initial Value | Is Default |
|--------|------|------------|---------------|------------|
| Vol50 | Volatility 50 Index | 0.50 | 10,000 | false |
| Vol100 | Volatility 100 Index | 1.00 | 50,000 | **true** |
| Vol200 | Volatility 200 Index | 2.00 | 100,000 | false |
| Vol300 | Volatility 300 Index | 3.00 | 200,000 | false |

**Common Parameters (all instruments)**:
- Interest Rate: 0
- Quanto Drift: 0
- Precision: 0.001

### 7.3 Data Access Patterns

| Operation | Frequency | Pattern |
|-----------|-----------|---------|
| List all instruments | Medium | Full table scan (4 rows) |
| Get instrument by symbol | High | Primary key lookup |
| Check if active | High | Primary key lookup + boolean check |
| List active symbols | Medium | Filtered scan |

### 7.4 Migration Strategy

**Location**: `internal/market/migrations/`

**Migration 001**: Create instruments table
- Creates table structure
- Inserts seed data

**Approach**: Golang-migrate or manual SQL scripts run at deployment.

---

## 8. Security Architecture

### 8.1 Authentication

**V1 Approach**: No authentication required for market endpoints.
- Market data is public reference information
- No sensitive data exposed
- Future versions may add JWT for rate limiting purposes

### 8.2 Authorization

Not applicable - all data is publicly accessible.

### 8.3 Data Protection

- No personally identifiable information (PII)
- No sensitive data in instruments table
- Standard PostgreSQL connection encryption (TLS)

### 8.4 API Security

| Measure | Implementation |
|---------|----------------|
| Rate Limiting | 100 requests/minute per IP |
| Input Validation | Symbol format validation |
| SQL Injection | Parameterized queries via sqlx |

---

## 9. Performance & Scalability

### 9.1 Performance Requirements

| Metric | Target | Rationale |
|--------|--------|-----------|
| List instruments p95 | < 50ms | Simple query, 4 rows |
| Get instrument p95 | < 20ms | Primary key lookup |
| Throughput | 1000 req/s | Expected trading load |

### 9.2 Scalability Strategy

**Current Design**: Single instance sufficient for V1.
- Only 4 instruments (fixed dataset)
- Read-only operations
- No write contention

**Future Considerations**:
- In-memory caching if read latency becomes critical
- Read replicas if connection pooling saturates

### 9.3 Caching Strategy

**V1**: No caching layer.
- Dataset is small (4 records)
- Database queries are fast
- Memory overhead of cache exceeds benefit

**Future**: If adding many instruments:
- Cache instrument list in memory
- TTL-based invalidation (5 minutes)
- Cache-aside pattern

### 9.4 Resource Management

| Resource | Configuration |
|----------|---------------|
| DB Connection Pool | 5-10 connections |
| Query Timeout | 5 seconds |
| Memory | < 50MB typical usage |

---

## 10. Error Handling & Resilience

### 10.1 Error Categories

| Category | Error Code | HTTP Status | Handling |
|----------|------------|-------------|----------|
| Not Found | ERR-MK-N4F | 404 | Return error response |
| Bad Request | ERR-MK-B4R | 400 | Return validation errors |
| Rate Limited | ERR-MK-R4L | 429 | Return retry-after header |
| Server Error | ERR-MK-S5X | 500 | Log error, return generic message |

### 10.2 Error Response Format

```json
{
  "error": {
    "code": "ERR-MK-N4F",
    "message": "Instrument not found",
    "details": "No instrument exists with symbol 'InvalidSymbol'"
  }
}
```

### 10.3 Retry Strategies

Not applicable - all operations are idempotent reads.

### 10.4 Circuit Breakers

Not required - no external service dependencies.

### 10.5 Monitoring Points

| Metric | Type | Alert Threshold |
|--------|------|-----------------|
| Request latency | Histogram | p95 > 100ms |
| Error rate | Counter | > 1% of requests |
| DB connection failures | Counter | Any occurrence |
| Health check failures | Gauge | Failed health check |

---

## 11. External Dependencies

### 11.1 Services

None - Market is a foundational module with no service dependencies.

### 11.2 APIs

None - Market does not consume external APIs.

### 11.3 Libraries

| Library | Version | Purpose |
|---------|---------|---------|
| github.com/gin-gonic/gin | v1.9+ | HTTP routing |
| github.com/jmoiron/sqlx | v1.3+ | Database operations |
| github.com/shopspring/decimal | v1.3+ | Precise decimal handling |
| github.com/lib/pq | v1.10+ | PostgreSQL driver |
| github.com/stretchr/testify | v1.8+ | Test assertions |

---

## 12. Deployment Requirements

### 12.1 Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `DATABASE_URL` | PostgreSQL connection string | Yes | - |
| `PORT` | HTTP server port | No | 8080 |
| `LOG_LEVEL` | Logging verbosity | No | info |

### 12.2 Health Check Endpoint

**Path**: `/health`

**Response** (200 OK):
```json
{
  "status": "healthy",
  "service": "market",
  "timestamp": "2026-01-19T14:00:00Z"
}
```

**Checks Performed**:
- Database connectivity (ping)

### 12.3 Startup Dependencies

| Dependency | Check Method |
|------------|--------------|
| PostgreSQL | Connection + ping |

**Startup Sequence**:
1. Load environment configuration
2. Connect to PostgreSQL
3. Run migrations (if configured)
4. Execute seed data upsert
5. Start HTTP server
6. Health endpoint becomes available

### 12.4 Database Initialization

**Migrations Location**: `internal/market/migrations/`

**Seed Data**: Run automatically on startup via upsert logic.

**Schema Initialization**:
```bash
# Run migrations
migrate -path internal/market/migrations -database "$DATABASE_URL" up

# Seed data runs automatically on application start
```

### 12.5 Container Configuration

**Base Image**: `golang:1.21-alpine` (build) / `alpine:3.19` (runtime)

**Dockerfile Considerations**:
```dockerfile
# Multi-stage build for minimal image
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o market ./cmd/market

FROM alpine:3.19
COPY --from=builder /app/market /market
EXPOSE 8080
CMD ["/market"]
```

---

## 13. Development Guidelines

### 13.1 Code Organization

- One file per logical component
- Interfaces in separate files from implementations
- Tests co-located with source files

### 13.2 Testing Strategy

**Coverage Target**: 70%

| Test Type | Scope | Tools |
|-----------|-------|-------|
| Unit Tests | Service, Repository logic | testify, sqlmock |
| Integration Tests | Full request flow | httptest, testcontainers |

**Test Cases**:

| ID | Component | Scenario | Expected Result |
|----|-----------|----------|-----------------|
| TC-MK-L1A | Handler | List all instruments | Returns 4 instruments with count |
| TC-MK-L2B | Handler | List with active_only=true | Returns only active instruments |
| TC-MK-G3C | Handler | Get valid instrument | Returns instrument details |
| TC-MK-G4D | Handler | Get invalid instrument | Returns 404 error |
| TC-MK-S5E | Service | GetInstrumentParams valid | Returns params struct |
| TC-MK-S6F | Service | GetInstrumentParams invalid | Returns ErrInstrumentNotFound |
| TC-MK-A7G | Service | IsInstrumentActive valid active | Returns true |
| TC-MK-A8H | Service | IsInstrumentActive valid inactive | Returns false |
| TC-MK-A9I | Service | IsInstrumentActive invalid | Returns error |
| TC-MK-R0J | Repository | FindAll | Returns all 4 instruments |
| TC-MK-R1K | Repository | FindBySymbol Vol100 | Returns Vol100 instrument |
| TC-MK-R2L | Repository | FindBySymbol unknown | Returns nil |
| TC-MK-D3M | Seed | Upsert instruments | Creates/updates 4 records |

### 13.3 Deployment Model

- Part of monolith application
- Single container with all modules
- Health check at `/health`

### 13.4 Configuration Management

- Environment variables for runtime config
- Seed data compiled into binary
- No external configuration files needed

---

## 14. Implementation Order

### Phase 1: Foundation
1. **Models**: Define Instrument entity and errors
2. **Repository**: Implement database operations
3. **Migrations**: Create instruments table schema

### Phase 2: Core Logic
4. **Seed**: Implement seed data and upsert logic
5. **Service**: Implement service layer with internal API

### Phase 3: API Layer
6. **Handlers**: Implement REST endpoints
7. **Routes**: Register handlers with Gin router

### Phase 4: Testing & Integration
8. **Unit Tests**: Service and repository tests
9. **Integration Tests**: Full endpoint tests
10. **Health Check**: Implement health endpoint

---

## 15. API Reference

### 15.1 Public API Summary

| Endpoint ID | Method | Path | Description |
|-------------|--------|------|-------------|
| API-MK-L4R | GET | `/v1/instruments` | List all instruments |
| API-MK-D7K | GET | `/v1/instruments/{symbol}` | Get instrument by symbol |

See [`workspace/output/api/market_public.md`](../api/market_public.md) for full API specification.

### 15.2 Internal API Summary

| Function | Signature | Purpose |
|----------|-----------|---------|
| GetInstrumentParams | `(symbol string) (*InstrumentParams, error)` | Get GBM parameters for trading |
| IsInstrumentActive | `(symbol string) (bool, error)` | Validate tradeable status |
| ListActiveInstruments | `() ([]string, error)` | Get list of active symbols |

---

## Changelog

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial service specification |
