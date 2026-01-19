# Services Specifications Preferences

## Overview
This document tracks all user directives, decisions, and clarifications that affect service specifications.
**Important**: This document represents the CURRENT desired state, not a history of changes.

## Mode History
- 2026-01-19: New Mode - Created accounts service specification (first service)
- 2026-01-19: New Mode - Created market service specification (second service)
- 2026-01-19: New Mode - Created trading service specification (third service)

## User Input Log

### Entry 1: Module Organization Approach
**Type**: Question/Answer
**Question**: Before I proceed with detailed service design and specifications, is there anything specific about module organization, technology choices, or implementation patterns you'd like to mention?
**Final User Decision**: Proceed with the default approach - Go/Gin/PostgreSQL with standard layered architecture as defined in workspace preferences
**Context**: First service specification being created, establishing patterns for subsequent services
**Impact**: All services will follow layered architecture (handlers/service/repository/models) pattern
**Date**: 2026-01-19

## Decision Categories

### Service Structure
**Decision**: Standard layered architecture with handlers, service, repository, and models directories
**Rationale**: Matches workspace preferences, provides clear separation of concerns, enables independent testing
**Alternatives Considered**: 
- Flat structure with minimal files (rejected - not appropriate for Score 5 complexity)
- Dependency injection container (not needed for current scale)
**Trade-offs**: Slightly more boilerplate, but better maintainability and testability
**Related Entries**: Entry 1

### Technology Stack
**Decision**: Go 1.21+, Gin framework, PostgreSQL 15+, sqlx for database operations
**Rationale**: Workspace preferences mandate these choices; appropriate for financial operations requiring ACID compliance
**Alternatives Considered**: None - following workspace preferences
**Trade-offs**: Go requires more explicit error handling, but provides type safety and performance
**Related Entries**: Entry 1

### Module Design
**Decision**: Clean interfaces between layers, domain errors in models package, DTOs separate from domain models
**Rationale**: Enables mocking for tests, keeps concerns separated, allows API response format to evolve independently
**Alternatives Considered**: Shared models between layers (rejected - creates tight coupling)
**Trade-offs**: Some duplication between DTOs and domain models
**Related Entries**: Entry 1

### Implementation Guidelines
**Decision**: 70% test coverage target, golangci-lint for linting, gofmt for formatting
**Rationale**: Workspace preferences specify these standards
**Alternatives Considered**: None - following workspace preferences
**Trade-offs**: Strict linting may require more initial setup time
**Related Entries**: Entry 1

## General Service Standards

### Naming Conventions
- **Services**: Lowercase single words (accounts, trading, market)
- **Packages**: Lowercase single words (handlers, service, repository, models)
- **Files**: snake_case with component suffix (account_handler.go)
- **Test IDs**: TC-[SERVICE]-[3CHAR] format (e.g., TC-AC-A1B)

### Common Patterns
- **Error Handling**: Domain errors defined in models/errors.go, mapped to HTTP codes in handlers
- **Idempotency**: UUID-based keys stored with reference_id in transactions
- **Transaction Management**: SERIALIZABLE isolation for financial operations
- **Health Checks**: `/health` endpoint required for all services

### Database Conventions
- **Table names**: Lowercase plural (accounts, transactions)
- **Column names**: snake_case
- **Primary keys**: VARCHAR with service-specific prefixes (SW for accounts)
- **Timestamps**: TIMESTAMP WITH TIME ZONE, default NOW()

### API Response Formats
- **Money values**: Decimal strings with 2 decimal places ("100.00")
- **Dates**: ISO 8601 format (YYYY-MM-DDTHH:mm:ss.sssZ)
- **IDs**: String type with service-specific prefixes

## Service-Specific Preferences

### [accounts] Technology Stack
- Go 1.21+ with Gin framework
- PostgreSQL 15+ with SERIALIZABLE isolation for balance operations
- sqlx for database queries
- shopspring/decimal for money handling

### [accounts] Module Structure
- handlers/ - HTTP request handling
- service/ - Business logic + internal API
- repository/ - Database operations
- models/ - Domain entities and errors
- migrations/ - Database schema versioning

### [accounts] Testing Approach
- Unit tests with testify assertions
- Repository tests with sqlmock
- Integration tests for full request flow
- 70% coverage target

### [market] Technology Stack
- Go 1.21+ with Gin framework
- PostgreSQL 15+ with standard READ COMMITTED isolation (reference data only)
- sqlx for database queries
- shopspring/decimal for precision numeric handling

### [market] Module Structure
- handlers/ - HTTP request handling
- service/ - Business logic + internal API
- repository/ - Database operations
- models/ - Domain entities and errors
- seed/ - Initial data seeding
- migrations/ - Database schema versioning

### [market] Design Decisions
- Simple flat structure appropriate for limited scope (reference data only)
- No authentication required for V1 (public reference data)
- Seed data compiled into binary, upserted on startup
- No caching layer needed (4 records, fast queries)

### [market] Testing Approach
- Unit tests with testify assertions
- Repository tests with sqlmock
- Integration tests for full endpoint flow
- 13 test cases defined (TC-MK-L1A through TC-MK-D3M)
- 70% coverage target

### [trading] Technology Stack
- Go 1.21+ with Gin framework
- PostgreSQL 15+ with SERIALIZABLE isolation for trade execution
- sqlx for database queries with JSONB handling
- shopspring/decimal for price and money precision
- crypto/rand for GBM random number seeding

### [trading] Module Structure
- handlers/ - HTTP request handling
- service/ - Trade lifecycle and business logic
- gbm/ - Geometric Brownian Motion price generation
- repository/ - Database operations with JSONB
- models/ - Domain entities (Proposal, Contract, Candle)
- migrations/ - Database schema versioning

### [trading] Design Decisions
- GBM module isolated for testability and potential future enhancements
- JSONB storage for 40-candle series (efficient, native PostgreSQL)
- UUID identifiers for proposals and contracts (unpredictable, secure)
- One active proposal per account rule enforced via unique index
- Payout formula: stake / 0.53 (~1.887x stake)
- Tie = loss rule (strictly greater/less required for win)

### [trading] Module Dependencies
- accounts module: GetBalance, DebitAccount, CreditAccount, RecordZeroPayout
- market module: GetInstrumentParams, IsInstrumentActive

### [trading] Testing Approach
- Unit tests with testify assertions
- Repository tests with sqlmock and JSONB handling
- GBM algorithm correctness tests
- Integration tests for full trade flow
- 27 test cases defined (TC-TR-P1A through TC-TR-I2A)
- 70% coverage target

---

## Usage Notes

These preferences serve as the baseline for all service specifications in this workspace. Service-specific overrides are labeled with the service name in brackets (e.g., [accounts]).

When adding new services, inherit these standards unless there's a specific reason to deviate.
