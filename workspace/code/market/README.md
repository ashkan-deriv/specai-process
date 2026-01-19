# Market Service

**Service ID**: SVC-MK-Q2M  
**Version**: 1.0

The Market service provides reference data for tradeable volatility instruments in the Swipe Game platform. It manages the four predefined volatility series (Vol50, Vol100, Vol200, Vol300) and their GBM parameters.

## Overview

- **Purpose**: Read-only reference data provider for volatility instruments
- **Tech Stack**: Go 1.21+, Gin, PostgreSQL, sqlx
- **Dependencies**: None (foundational module)

## Features

### Public API Endpoints
| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/instruments` | List all instruments with optional `active_only` filter |
| GET | `/v1/instruments/{symbol}` | Get instrument by symbol |
| GET | `/health` | Health check endpoint |

### Internal API (for Trading Module)
- `GetInstrumentParams(symbol)` - Get GBM parameters
- `IsInstrumentActive(symbol)` - Check if instrument is tradeable
- `ListActiveInstruments()` - Get list of active symbols

## Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 15+

### Configuration
Copy the example environment file and configure:
```bash
cp .env.example .env
# Edit .env with your settings
```

### Running Locally
```bash
# Run migrations
migrate -path ./migrations -database "$DATABASE_URL" up

# Start the service
go run ./cmd/market
```

### Running with Docker
```bash
# Build the image
docker build -t swipegame/market .

# Run the container
docker run -p 8080:8080 \
  -e DATABASE_URL="postgresql://user:pass@host:5432/dbname" \
  swipegame/market
```

## Project Structure

```
market/
├── cmd/market/         # Application entry point
│   └── main.go
├── config/             # Configuration management
│   └── config.go
├── handlers/           # HTTP handlers and DTOs
│   ├── dto.go
│   └── handlers.go
├── models/             # Domain entities and errors
│   ├── instrument.go
│   └── errors.go
├── repository/         # Database operations
│   └── repository.go
├── service/            # Business logic
│   └── service.go
├── seed/               # Initial data seeding
│   └── instruments.go
├── migrations/         # Database migrations
│   ├── 001_create_instruments.up.sql
│   └── 001_create_instruments.down.sql
├── tests/              # Unit tests
│   └── service_test.go
├── Dockerfile
├── go.mod
└── README.md
```

## Instruments

The service provides four predefined volatility instruments:

| Symbol | Name | Volatility | Initial Value | Default |
|--------|------|------------|---------------|---------|
| Vol50 | Volatility 50 Index | 50% | 10,000 | No |
| Vol100 | Volatility 100 Index | 100% | 50,000 | **Yes** |
| Vol200 | Volatility 200 Index | 200% | 100,000 | No |
| Vol300 | Volatility 300 Index | 300% | 200,000 | No |

All instruments have:
- Interest Rate: 0
- Quanto Drift: 0
- Precision: 0.001

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./tests/...
```

## API Examples

### List All Instruments
```bash
curl http://localhost:8080/v1/instruments
```

### List Active Instruments Only
```bash
curl http://localhost:8080/v1/instruments?active_only=true
```

### Get Single Instrument
```bash
curl http://localhost:8080/v1/instruments/Vol100
```

### Health Check
```bash
curl http://localhost:8080/health
```

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| ERR-MK-N4F | 404 | Instrument not found |
| ERR-MK-B4R | 400 | Invalid request |
| ERR-MK-R4L | 429 | Rate limit exceeded |
| ERR-MK-S5X | 500 | Internal server error |

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `PORT` | No | 8080 | HTTP server port |
| `LOG_LEVEL` | No | info | Logging level (debug, info, warn, error) |
| `ENVIRONMENT` | No | development | Deployment environment |

## Database

### Running Migrations

Using golang-migrate:
```bash
# Up
migrate -path ./migrations -database "$DATABASE_URL" up

# Down
migrate -path ./migrations -database "$DATABASE_URL" down
```

### Seed Data

Instrument data is automatically seeded on application startup using upsert logic. This ensures idempotency - the application can be restarted multiple times without data duplication.

## License

Proprietary - Swipe Game Platform
