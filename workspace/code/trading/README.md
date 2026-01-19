# Trading Service

**Service ID**: SVC-TR-L8K  
**Version**: 1.0

The Trading service manages the complete trade lifecycle for the Swipe Game platform—from proposal generation through execution to portfolio management. It owns the GBM (Geometric Brownian Motion) price series generation algorithm and handles all trading business logic including win/loss evaluation and payout calculation.

## Features

- **Trade Proposals**: Generate 20-candle price snapshots using GBM algorithm
- **Trade Execution**: Execute trades with atomic result evaluation
- **Portfolio Management**: View trade history with filtering and pagination
- **Account Statistics**: All-time trading performance metrics
- **GBM Algorithm**: Cryptographically-seeded price series generation

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/accounts/{account_id}/proposals` | Create a new trade proposal |
| POST | `/v1/proposals/{proposal_id}/execute` | Execute a trade with direction |
| GET | `/v1/accounts/{account_id}/contracts` | List contracts with filters |
| GET | `/v1/accounts/{account_id}/summary` | Get account trading statistics |
| GET | `/v1/contracts/{contract_id}` | Get contract details |
| GET | `/health` | Service health check |

## Directory Structure

```
trading/
├── cmd/trading/main.go      # Entry point
├── config/config.go         # Configuration
├── handlers/                 # HTTP handlers
│   ├── dto.go               # Request/Response DTOs
│   └── handlers.go          # Handler implementations
├── models/                   # Domain models
│   ├── candle.go            # Candle value object
│   ├── contract.go          # Contract entity
│   ├── direction.go         # Direction enum
│   ├── errors.go            # Domain errors
│   ├── proposal.go          # Proposal entity
│   └── result.go            # Result enum
├── gbm/                      # GBM algorithm
│   └── generator.go         # Price series generation
├── repository/               # Data access
│   └── repository.go        # Repository implementation
├── service/                  # Business logic
│   └── service.go           # Service implementation
├── migrations/               # Database migrations
├── tests/                    # Unit tests
├── Dockerfile               # Container definition
└── go.mod                   # Go module definition
```

## Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `PORT` | No | 8080 | HTTP server port |
| `LOG_LEVEL` | No | info | Logging level (debug, info, warn, error) |
| `DB_MAX_CONNECTIONS` | No | 25 | Maximum database connections |
| `DB_MIN_CONNECTIONS` | No | 5 | Minimum database connections |
| `PROPOSAL_TTL` | No | 5m | Proposal expiration time |
| `ENABLE_MIGRATIONS` | No | true | Run migrations on startup |

## Business Rules

### Proposal Rules
- Proposals expire 5 minutes after creation
- Only one active proposal per account
- Creating a new proposal invalidates any previous unused proposal

### Stake Rules
- Minimum stake: $1.00
- Maximum stake: $1,000.00
- Precision: 2 decimal places

### Payout Rules
- Payout formula: `payout = stake / 0.53` (~1.887x stake)
- Winning trades receive full payout
- Losing trades receive $0.00 payout

### Win/Loss Rules
- Direction "up" wins if `exit_close > reference_close`
- Direction "down" wins if `exit_close < reference_close`
- Tie condition (equal prices) always results in loss

## Development

### Prerequisites
- Go 1.21+
- PostgreSQL 15+

### Running Locally

```bash
# Set environment variables
export DATABASE_URL="postgresql://user:pass@localhost:5432/swipe_game?sslmode=disable"

# Run the service
go run ./cmd/trading
```

### Running Tests

```bash
go test -v ./...
```

### Building Docker Image

```bash
docker build -t trading:latest .
```

### Running with Docker

```bash
docker run -p 8080:8080 \
  -e DATABASE_URL="postgresql://user:pass@host:5432/swipe_game" \
  trading:latest
```

## Database Schema

### proposals table
- Stores pending trade proposals with 20-candle snapshots
- One active proposal per account (unique index)
- Automatically cleaned up on execution or expiration

### contracts table
- Stores executed trades with full 40-candle series
- Indexed for efficient portfolio queries
- Supports filtering by date, series, and result

## Dependencies

### Internal Modules (Modular Monolith)
- **accounts**: Balance validation and updates
- **market**: Instrument parameters for GBM

### External Libraries
- `gin-gonic/gin`: HTTP framework
- `jmoiron/sqlx`: SQL toolkit
- `shopspring/decimal`: Decimal arithmetic
- `google/uuid`: UUID generation
- `rs/zerolog`: Structured logging

## API Examples

### Create Proposal

```bash
curl -X POST http://localhost:8080/v1/accounts/SW1001/proposals \
  -H "Content-Type: application/json" \
  -d '{"stake": "10.00", "series": "Vol100"}'
```

### Execute Trade

```bash
curl -X POST http://localhost:8080/v1/proposals/{proposal_id}/execute \
  -H "Content-Type: application/json" \
  -d '{"direction": "up"}'
```

### List Contracts

```bash
curl "http://localhost:8080/v1/accounts/SW1001/contracts?series=Vol100&result=won&limit=10"
```

### Get Account Summary

```bash
curl http://localhost:8080/v1/accounts/SW1001/summary
```

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| ERR-TR-S1A | 400 | Invalid stake amount |
| ERR-TR-S2B | 400 | Invalid series |
| ERR-TR-D1A | 400 | Invalid direction |
| ERR-TR-P3A | 400 | Proposal not found |
| ERR-TR-P4B | 410 | Proposal expired |
| ERR-TR-P5C | 409 | Proposal already used |
| ERR-TR-B1A | 402 | Insufficient balance |
| ERR-TR-C6A | 404 | Contract not found |
| ERR-AC-N1A | 404 | Account not found |
| ERR-TR-A2B | 403 | Access denied |

## Changelog

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | 2026-01-19 | Initial implementation |
