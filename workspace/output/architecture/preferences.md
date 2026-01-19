# Architecture Preferences

## Overview
This document tracks all user directives, decisions, and clarifications that affect service architecture.
**Important**: This document represents the CURRENT desired state, not a history of changes.

## Mode History
- 2026-01-19: New Mode - Initial architecture creation for Swipe Game

---

## User Input Log

### Entry 1: Architecture Style Approval
**Type**: Question/Answer
**Question**: Before I proceed with detailed architecture design, is there anything specific about service boundaries, communication patterns, or technology choices you'd like to mention?
**Final User Decision**: Proceed with the proposed modular monolith architecture
**Context**: Initial service analysis presented three backend modules (accounts, trading, market) plus frontend
**Impact**: Architecture proceeds with Modular Monolith pattern based on PRD complexity score of 5/10
**Date**: 2026-01-19

---

## Decision Categories

### Service Boundaries

#### Architecture Pattern
**Decision**: Modular Monolith with three backend modules
**Rationale**: PRD complexity score of 5/10 falls within 4-7 range; workspace preferences specify Modular Monolith for this range
**Alternatives Considered**: Monolith (too simple for domain separation), Microservices (overkill for V1 complexity)
**Trade-offs**: Simpler operations than microservices; future decomposition path available; atomic transactions remain easy
**Related Entries**: Entry 1

#### Module Structure
**Decision**: Four logical services: accounts, trading, market, frontend
**Rationale**: Direct mapping from domain model boundaries (Accounts Domain, Trading Domain, Market Domain) plus presentation layer
**Alternatives Considered**: Combined trading+market module; separate API gateway module
**Trade-offs**: Clean separation enables independent development; slight overhead in module interfaces
**Related Entries**: Entry 1

### Communication Patterns

#### Inter-Module Communication
**Decision**: Direct function calls between backend modules
**Rationale**: Single process simplifies communication; no network overhead; atomic transactions straightforward
**Alternatives Considered**: Internal REST APIs, Event-driven messaging
**Trade-offs**: Tighter coupling within monolith; easier refactoring; simpler error handling
**Related Entries**: Entry 1

#### Frontend-Backend Communication
**Decision**: REST API with synchronous HTTP
**Rationale**: Workspace preference for REST; simple request-response pattern fits game flow
**Alternatives Considered**: GraphQL, WebSocket for real-time
**Trade-offs**: Well-understood pattern; stateless; may need polling for balance updates
**Related Entries**: Entry 1

### Data Strategy

#### Database Architecture
**Decision**: Single PostgreSQL instance with logical table separation
**Rationale**: Modular monolith pattern; atomic transactions across modules required for trading
**Alternatives Considered**: Database per module; shared schema
**Trade-offs**: Easier transactions; potential for tighter coupling; simpler operations
**Related Entries**: Entry 1

#### Transaction Isolation
**Decision**: SERIALIZABLE isolation for financial operations
**Rationale**: Prevents double-spend and race conditions in trading
**Alternatives Considered**: READ COMMITTED with row-level locking
**Trade-offs**: Higher contention risk; strongest consistency guarantees
**Related Entries**: Entry 1

### Technology Preferences

#### Backend Stack
**Decision**: Go with Gin framework
**Rationale**: Workspace preference; excellent concurrency; strong typing
**Alternatives Considered**: None (workspace mandated)
**Trade-offs**: Smaller ecosystem than Node/Python; excellent performance
**Related Entries**: N/A (from workspace preferences)

#### Frontend Stack
**Decision**: Flutter with Riverpod
**Rationale**: PRD specification; cross-platform capability
**Alternatives Considered**: None (PRD mandated)
**Trade-offs**: Single codebase for iOS/Android/Web; Dart learning curve
**Related Entries**: N/A (from PRD)

#### Database
**Decision**: Self-managed PostgreSQL on AWS
**Rationale**: User decision from requirements phase; workspace preference
**Alternatives Considered**: Supabase (product brief original)
**Trade-offs**: Full control; more operational overhead; no external dependencies
**Related Entries**: N/A (from requirements preferences)

---

## Step-Specific Sections

### Service Boundaries

**Guiding Principles**:
1. Each module aligns with exactly one bounded context from domain model
2. Data ownership is exclusive to owning module
3. Cross-module access only through defined interfaces
4. Module boundaries can evolve to service boundaries if scaling requires

**Module to Domain Mapping**:
| Module | Domain | Entities Owned |
|--------|--------|----------------|
| accounts | DOM-AC-K3M | Account, Transaction |
| trading | DOM-TR-L8K | Proposal, Contract |
| market | DOM-MK-Q2M | Instrument |
| frontend | (Presentation) | Local settings only |

### Communication Patterns

**Within Monolith**: Direct function calls through service interfaces
**Frontend to Backend**: REST API over HTTPS
**Database Access**: Repository pattern with dependency injection

**Transaction Boundaries**:
- Trade execution: accounts + trading in single DB transaction
- Deposit/Withdraw: accounts only, idempotent
- Proposal creation: trading + accounts (balance check)

### Data Strategy

**Data Ownership**: Each module owns its tables exclusively
**Cross-Module References**: By ID only (account_id, instrument_symbol)
**Audit Trail**: Transaction entity provides complete financial history
**Candle Storage**: JSONB arrays for 40-candle series in contracts

### Technology Preferences

**Backend**:
- Language: Go 1.21+
- Framework: Gin
- Database: PostgreSQL 15+
- API Style: REST with OpenAPI 3.0

**Frontend**:
- Framework: Flutter 3.x
- State: Riverpod
- UI Kit: Quill Design System
- Chart: CustomPainter

**Infrastructure**:
- Containers: Docker
- CI/CD: GitHub Actions
- Cloud: AWS
- Database: Self-managed PostgreSQL

---

## Notes

### Architectural Constraints
1. Single Go binary deployment for backend
2. No external service dependencies (self-sufficient platform)
3. All financial operations require atomic transactions
4. 5-minute proposal TTL is fixed, not configurable
5. Instruments are seed data, not user-managed

### Future Decomposition Path
If scaling requires microservices:
1. accounts → standalone service with its own database
2. trading → standalone service, async communication with accounts
3. market → could remain library or become service
4. Add API gateway for routing

### Out of Scope
1. Authentication (Phase 2)
2. Broker integration
3. Real-time WebSocket updates
4. Distributed caching
5. Database replication
