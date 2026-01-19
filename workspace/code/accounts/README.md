# Accounts Service

**Service ID**: SVC-AC-K3M  
**Version**: 1.0  

The Accounts service manages trading accounts and all financial operations within the Swipe Game platform. It serves as the single source of truth for account balances, deposits, withdrawals, and the complete transaction audit trail.

## Features

- Account creation with unique SW-prefixed identifiers
- Balance queries and real-time updates
- Deposit operations with idempotency
- Withdrawal operations with balance validation
- Transaction recording for complete audit trail
- Internal APIs for trading module integration

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.21+ |
| Web Framework | Gin |
| Database | PostgreSQL 15+ |
| SQL Toolkit | sqlx |
| Validation | go-playground/validator |
| Logging | zerolog |

## Directory Structure

```
accounts/
├── cmd/accounts/         # Application entry point
├── config/               # Configuration loading
├── handlers/             # HTTP request handlers
├── models/               # Domain entities
├── repository/           # Database operations
├── service/              # Business logic
├── migrations/           # Database migrations
├── tests/                # Unit tests
├── Dockerfile
└── README.md
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/accounts` | Create new trading account |
| GET | `/v1/accounts/{account_id}` | Get account details with balance |
| POST | `/v1/accounts/{account_id}/deposit` | Deposit funds (idempotent) |
| POST | `/v1/accounts/{account_id}/withdraw` | Withdraw funds (idempotent) |
| GET | `/health` | Health check endpoint |

## Internal APIs (for Trading Module)

| Function | Purpose |
|----------|---------|
| `GetBalance(accountID)` | Validate funds before proposal/trade |
| `DebitAccount(accountID, amount, refID)` | Deduct stake for trade |
| `CreditAccount(accountID, amount, refID)` | Credit payout for winning trade |
| `RecordZeroPayout(accountID, refID)` | Record $0 payout for losing trade |

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher
- Docker (optional, for containerized deployment)

### Local Development

1. **Clone and install dependencies**:
   ```bash
   cd workspace/code/accounts
   go mod download
   ```

2. **Set up environment variables**:
   ```bash
   cp .env.example .env
   # Edit .env with your database connection string
   ```

3. **Run database migrations**:
   ```bash
   # Migrations run automatically on startup if ENABLE_MIGRATIONS=true
   ```

4. **Start the service**:
   ```bash
   go run ./cmd/accounts
   ```

### Docker

1. **Build the image**:
   ```bash
   docker build -t accounts:latest .
   ```

2. **Run the container**:
   ```bash
   docker run -p 8080:8080 \
     -e DATABASE_URL=postgresql://user:pass@host:5432/swipe_game_db \
     accounts:latest
   ```

## Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `PORT` | No | 8080 | HTTP server port |
| `LOG_LEVEL` | No | info | Logging level |
| `DB_MAX_CONNECTIONS` | No | 25 | Max database connections |
| `DB_MIN_CONNECTIONS` | No | 5 | Min database connections |
| `ENABLE_MIGRATIONS` | No | true | Run migrations on startup |

## Testing

Run unit tests:
```bash
go test ./...
```

Run with coverage:
```bash
go test ./... -cover
```

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| ERR-AC-V2L | 400 | Invalid currency code |
| ERR-AC-X5N | 400 | External ID too long |
| ERR-AC-A7B | 400 | Invalid amount format |
| ERR-AC-B8C | 400 | Invalid idempotency key |
| ERR-AC-F2G | 402 | Insufficient balance |
| ERR-AC-K8M | 404 | Account not found |
| ERR-AC-D1E | 409 | Idempotency key conflict |
| ERR-AC-S9Q | 500 | Internal server error |

## User Stories Coverage

- US-AC-T1A: View current account balance
- US-AC-A1A: Create new trading account
- US-AC-A2B: Unique ID with SW prefix
- US-AC-A3C: Set currency at creation
- US-AC-A4D: Optional external_id for broker
- US-AC-A5E: Query account balance
- US-AC-A6F: Deposit funds to account
- US-AC-A7G: Withdraw funds from account
- US-AC-A8H: Reject withdrawal if insufficient balance
- US-AC-A9I: Deposit idempotency
- US-AC-A10J: Withdraw idempotency
- US-AC-A11K: Create transaction record
- US-AC-A12L: Response with balance and transaction ID
- US-AC-A13M: STAKE and PAYOUT transactions for trades
- US-AC-A14N: Immutable transaction records
- US-XU-F1A: Deposit immediately available
- US-XU-F2B: Real-time balance consistency

## License

Internal use only - Swipe Game Platform
