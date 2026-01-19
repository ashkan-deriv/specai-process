# Development Preferences

## Overview
This document tracks all user directives, decisions, and clarifications that affect the development phase across all services.
**Important**: This document represents the CURRENT desired state, not a history of changes.

## Mode History
- 2026-01-19: New Mode - Initial accounts service development
- 2026-01-19: New Mode - Market service development
- 2026-01-19: New Mode - Trading service development

---

## General Development Standards

### Code Organization
**Decision**: Follow standard layered architecture (Handlers → Service → Repository)
**Rationale**: PRD complexity score of 5 indicates standard complexity requiring clear separation of concerns
**Trade-offs**: Slight overhead vs. simplicity, but better maintainability and testability

### Naming Conventions
**Decision**: Follow language-specific conventions
- Go: camelCase for variables/functions, PascalCase for exported items
- Package names: lowercase, single word
- File names: snake_case with component suffix (e.g., account_handler.go)

### Error Handling
**Decision**: Wrap errors with context, use domain-specific error types
**Implementation**: Custom error types in models/errors.go, mapped to HTTP status codes

---

## Technology Stack

### [accounts] Service
**Language**: Go 1.21+
**Web Framework**: Gin
**Database**: PostgreSQL 15+
**SQL Toolkit**: sqlx
**Validation**: go-playground/validator
**Logging**: zerolog
**Configuration**: envconfig

### [market] Service
**Language**: Go 1.21+
**Web Framework**: Gin
**Database**: PostgreSQL 15+
**SQL Toolkit**: sqlx
**Logging**: zerolog
**Configuration**: envconfig
**Note**: Read-only reference data service with no complex validation needs

### [trading] Service
**Language**: Go 1.21+
**Web Framework**: Gin
**Database**: PostgreSQL 15+
**SQL Toolkit**: sqlx
**Decimal Handling**: shopspring/decimal
**UUID Generation**: google/uuid
**RNG**: crypto/rand + math/rand (crypto-seeded)
**Validation**: go-playground/validator
**Logging**: zerolog
**Configuration**: envconfig
**Note**: Core trading service with GBM algorithm, manages complete trade lifecycle

---

## Implementation Patterns

### Transaction Isolation
**Decision**: Use SERIALIZABLE isolation for all financial operations
**Rationale**: Prevents double-spend and ensures atomic balance updates
**Trade-offs**: Higher contention possible, mitigated by retry logic

### Idempotency
**Decision**: UUID-based idempotency keys stored with transactions
**Implementation**: Check existing transaction by reference_id before processing
**Trade-offs**: Additional lookup per operation, but safe retries

### Account ID Generation
**Decision**: Sequential IDs with SW prefix (SW1001, SW1002, etc.)
**Implementation**: PostgreSQL sequence `account_id_seq` starting at 1001
**Rationale**: Human-readable, easy to communicate

### Decimal Handling
**Decision**: Use shopspring/decimal for all monetary values
**Rationale**: Avoids floating-point precision issues
**Storage**: DECIMAL(15,2) in PostgreSQL

---

## Code Organization

### Directory Structure
**Decision**: Standard layered structure per service
```
{service}/
├── cmd/{service}/    # Entry point
├── config/           # Configuration
├── handlers/         # HTTP handlers + DTOs
├── models/           # Domain entities + errors
├── repository/       # Database operations
├── service/          # Business logic
├── migrations/       # Database migrations
└── tests/            # Unit tests
```

---

## Integration Approach

### Internal APIs
**Decision**: Direct function calls within modular monolith
**Implementation**: Service layer exposes interface for other modules
**Example**: Trading module calls `accounts.GetBalance()` directly

### External APIs
**Decision**: REST endpoints following OpenAPI 3.0 specification
**Implementation**: Gin router with versioned paths (/v1/accounts)

---

## User Input Log

### Entry 1: Development Standards
**Type**: Question/Answer
**Question**: Before implementing the first service, is there anything specific about coding standards, implementation patterns, or development approach you'd like to mention?
**Final User Decision**: Proceed with default standards from workspace preferences and service specification
**Context**: First service development checkpoint
**Impact**: All services follow workspace and service specification defaults
**Date**: 2026-01-19

---

## Decision Categories

### Testing Strategy
**Decision**: Unit tests with mocked dependencies, target 70% coverage
**Rationale**: Workspace preference for coverage target
**Implementation**: testify for assertions, mock interfaces for repository layer

### Logging Strategy
**Decision**: Structured JSON logging with zerolog
**Fields**: timestamp, component, account_id, transaction_id, latency
**Level**: Configurable via LOG_LEVEL environment variable

### Configuration Strategy
**Decision**: Environment variable based configuration
**Implementation**: envconfig for parsing, sensible defaults for optional values
**Required variables**: DATABASE_URL only

---

## Notes

### Completed Services
1. **accounts** (SVC-AC-K3M) - 2026-01-19
   - Full implementation of public API (4 endpoints)
   - Internal APIs for trading module (4 functions)
   - Database migrations
   - Unit tests
   - Docker containerization
   - Health check endpoint

2. **market** (SVC-MK-Q2M) - 2026-01-19
   - Full implementation of public API (2 endpoints + health)
   - Internal APIs for trading module (3 functions)
   - Database migrations with seed data
   - Unit tests for service layer
   - Docker containerization
   - Health check endpoint

3. **trading** (SVC-TR-L8K) - 2026-01-19
   - Full implementation of public API (5 endpoints + health)
   - GBM price series generation algorithm
   - Trade proposal lifecycle management
   - Atomic trade execution with SERIALIZABLE isolation
   - Portfolio queries with filters and pagination
   - Account statistics calculation
   - Database migrations (proposals, contracts tables)
   - Comprehensive unit tests
   - Docker containerization
   - Health check endpoint

### Pending Services
- frontend (SVC-UI-A1B)
